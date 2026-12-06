// Package storage keeps reviews and the outbox in MariaDB.
package storage

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"book-review-api/internal/review"
)

// ErrUnavailable means the database could not be reached.
var ErrUnavailable = errors.New("database unavailable")

const enrichReviewMessage = "EnrichReview"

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
	dsn.ClientFoundRows = true // UPDATE reports matched rows, so an unchanged review is not "not found"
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
	return wrap(s.db.PingContext(ctx))
}

// BookIsKnown tells whether the book has already been fetched and still exists on Open Library.
func (s *Store) BookIsKnown(ctx context.Context, workID string) (bool, error) {
	var known bool
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM cached_books
			WHERE openlibrary_work_id = ? AND enriched_at IS NOT NULL AND unavailable_at IS NULL
		)`, workID).Scan(&known)
	return known, wrap(err)
}

// CreateReview saves the review and the task that enriches it in one transaction.
func (s *Store) CreateReview(ctx context.Context, r review.Review) error {
	payload, err := json.Marshal(map[string]string{
		"review_id":           r.ID.String(),
		"openlibrary_work_id": r.BookID,
	})
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return wrap(err)
	}
	defer tx.Rollback()

	// The book row is a placeholder until the enricher fills it in. If it exists already, nothing changes.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO cached_books (openlibrary_work_id, created_at) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE openlibrary_work_id = openlibrary_work_id`,
		r.BookID, r.CreatedAt); err != nil {
		return wrap(err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO book_reviews (id, openlibrary_work_id, review_text, score, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		r.ID.String(), r.BookID, r.Text, r.Score, r.Status, r.CreatedAt, r.UpdatedAt); err != nil {
		return wrap(err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO outbox_messages (message_type, payload, created_at) VALUES (?, ?, ?)`,
		enrichReviewMessage, payload, r.CreatedAt); err != nil {
		return wrap(err)
	}
	return wrap(tx.Commit())
}

func (s *Store) GetReview(ctx context.Context, id uuid.UUID) (review.Review, error) {
	var (
		r                                        review.Review
		rawID                                    string
		failureReason, title, description, cover sql.NullString
		authors, subjects                        sql.NullString
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT r.id, r.openlibrary_work_id, r.review_text, r.score, r.status, r.failure_reason,
		       r.created_at, r.updated_at,
		       b.title, b.authors, b.subjects, b.description, b.cover_url
		FROM book_reviews r
		JOIN cached_books b ON b.openlibrary_work_id = r.openlibrary_work_id
		WHERE r.id = ?`, id.String()).Scan(
		&rawID, &r.BookID, &r.Text, &r.Score, &r.Status, &failureReason,
		&r.CreatedAt, &r.UpdatedAt,
		&title, &authors, &subjects, &description, &cover)
	if errors.Is(err, sql.ErrNoRows) {
		return review.Review{}, review.ErrNotFound
	}
	if err != nil {
		return review.Review{}, wrap(err)
	}

	if r.ID, err = uuid.Parse(rawID); err != nil {
		return review.Review{}, fmt.Errorf("stored review ID %q: %w", rawID, err)
	}
	r.FailureReason = failureReason.String
	r.Book = review.Book{Title: title.String, Description: description.String, CoverURL: cover.String}
	if r.Book.Authors, err = decodeAuthors(authors); err != nil {
		return review.Review{}, err
	}
	if subjects.Valid {
		if err := json.Unmarshal([]byte(subjects.String), &r.Book.Subjects); err != nil {
			return review.Review{}, fmt.Errorf("stored subjects of %s: %w", r.BookID, err)
		}
	}
	return r, nil
}

// UpdateReview changes only the text and the score: the status belongs to the enricher.
func (s *Store) UpdateReview(ctx context.Context, id uuid.UUID, text string, score int, updatedAt time.Time) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE book_reviews SET review_text = ?, score = ?, updated_at = ? WHERE id = ?`,
		text, score, updatedAt, id.String())
	return affectedOne(result, err)
}

func (s *Store) DeleteReview(ctx context.Context, id uuid.UUID) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM book_reviews WHERE id = ?`, id.String())
	return affectedOne(result, err)
}

func affectedOne(result sql.Result, err error) error {
	if err != nil {
		return wrap(err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return wrap(err)
	}
	if rows == 0 {
		return review.ErrNotFound
	}
	return nil
}

func decodeAuthors(raw sql.NullString) ([]review.Author, error) {
	if !raw.Valid {
		return nil, nil
	}
	var stored []struct {
		Name      string `json:"name"`
		BirthDate string `json:"birth_date"`
		DeathDate string `json:"death_date"`
	}
	if err := json.Unmarshal([]byte(raw.String), &stored); err != nil {
		return nil, fmt.Errorf("stored authors: %w", err)
	}
	authors := make([]review.Author, len(stored))
	for i, a := range stored {
		authors[i] = review.Author{Name: a.Name, BirthDate: a.BirthDate, DeathDate: a.DeathDate}
	}
	return authors, nil
}

// wrap marks connection problems with ErrUnavailable, so they can be told apart from bugs.
func wrap(err error) error {
	if err == nil {
		return nil
	}
	var netErr net.Error
	if errors.Is(err, driver.ErrBadConn) || errors.Is(err, mysql.ErrInvalidConn) || errors.As(err, &netErr) {
		return fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return err
}
