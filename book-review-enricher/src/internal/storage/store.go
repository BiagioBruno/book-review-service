// Package storage writes book data and review statuses to MariaDB.
// The enricher never touches the review text or score: those belong to the API.
package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"book-review-enricher/internal/enrichment"
)

// Column sizes from schema.sql, in characters. TEXT holds 65535 bytes, so up
// to 16383 characters of four bytes each.
const (
	maxTitle       = 1024
	maxDescription = 16383
	maxReason      = 255
)

type Config struct {
	Host         string
	Port         string
	Name         string
	User         string
	Password     string
	MaxOpenConns int
}

// Open prepares a connection pool. It does not connect yet.
func Open(cfg Config) (*sql.DB, error) {
	dsn := mysql.NewConfig()
	dsn.Net = "tcp"
	dsn.Addr = net.JoinHostPort(cfg.Host, cfg.Port)
	dsn.DBName = cfg.Name
	dsn.User = cfg.User
	dsn.Passwd = cfg.Password
	dsn.ParseTime = true
	dsn.Loc = time.UTC
	dsn.Timeout = 3 * time.Second
	dsn.ReadTimeout = 10 * time.Second
	dsn.WriteTimeout = 10 * time.Second

	db, err := sql.Open("mysql", dsn.FormatDSN())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxOpenConns)
	db.SetConnMaxLifetime(5 * time.Minute)
	return db, nil
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) ReviewIsProcessing(ctx context.Context, reviewID uuid.UUID) (bool, error) {
	var processing bool
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM book_reviews WHERE id = ? AND status = 'PROCESSING')`,
		reviewID.String()).Scan(&processing)
	return processing, err
}

func (s *Store) CachedBook(ctx context.Context, workID string) (enrichment.CachedBook, error) {
	var (
		enrichedAt  sql.NullTime
		unavailable bool
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT enriched_at, unavailable_at IS NOT NULL FROM cached_books WHERE openlibrary_work_id = ?`,
		workID).Scan(&enrichedAt, &unavailable)
	if errors.Is(err, sql.ErrNoRows) {
		// The API always creates the row first; without it the book is simply unknown.
		return enrichment.CachedBook{}, nil
	}
	if err != nil {
		return enrichment.CachedBook{}, err
	}
	return enrichment.CachedBook{EnrichedAt: enrichedAt.Time, Unavailable: unavailable}, nil
}

func (s *Store) CompleteReview(ctx context.Context, task enrichment.Task, book *enrichment.Book, now time.Time) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if book != nil {
		authors, err := json.Marshal(book.Authors)
		if err != nil {
			return false, err
		}
		subjects, err := json.Marshal(book.Subjects)
		if err != nil {
			return false, err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE cached_books
			SET title = ?, authors = ?, subjects = ?, description = ?, cover_url = ?,
			    enriched_at = ?, unavailable_at = NULL
			WHERE openlibrary_work_id = ?`,
			truncate(book.Title, maxTitle), authors, subjects,
			nullIfEmpty(truncate(book.Description, maxDescription)), nullIfEmpty(book.CoverURL),
			now, task.WorkID); err != nil {
			return false, err
		}
	}
	completed, err := finishReview(ctx, tx, task.ReviewID, "COMPLETED", "", now)
	if err != nil {
		return false, err
	}
	return completed, tx.Commit()
}

func (s *Store) FailReview(ctx context.Context, task enrichment.Task, reason string, now time.Time) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	// The stored book data is kept: existing reviews of the book still show it.
	if _, err := tx.ExecContext(ctx, `
		UPDATE cached_books SET unavailable_at = ? WHERE openlibrary_work_id = ?`,
		now, task.WorkID); err != nil {
		return false, err
	}
	failed, err := finishReview(ctx, tx, task.ReviewID, "FAILED", truncate(reason, maxReason), now)
	if err != nil {
		return false, err
	}
	return failed, tx.Commit()
}

// finishReview moves a review out of PROCESSING. It changes nothing, and
// reports false, when the review was deleted or already finished.
func finishReview(ctx context.Context, tx *sql.Tx, reviewID uuid.UUID, status, reason string, now time.Time) (bool, error) {
	result, err := tx.ExecContext(ctx, `
		UPDATE book_reviews SET status = ?, failure_reason = ?, updated_at = ?
		WHERE id = ? AND status = 'PROCESSING'`,
		status, nullIfEmpty(reason), now, reviewID.String())
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}

func truncate(s string, maxChars int) string {
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s
	}
	return string(runes[:maxChars])
}

func nullIfEmpty(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}
