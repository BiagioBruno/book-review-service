//go:build integration

package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"

	"book-review-api/internal/review"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := mariadb.Run(ctx, "mariadb:13.1.2",
		mariadb.WithDatabase("book_review"),
		mariadb.WithUsername("book_review"),
		mariadb.WithPassword("test"),
		mariadb.WithScripts("../../../db/schema.sql"),
	)
	if err != nil {
		log.Fatalf("start MariaDB: %v", err)
	}
	host, _ := container.Host(ctx)
	port, _ := container.MappedPort(ctx, "3306/tcp")

	testDB, err = Open(Config{Host: host, Port: port.Port(), Name: "book_review", User: "book_review", Password: "test", MaxOpenConns: 5})
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	code := m.Run()
	testDB.Close()
	container.Terminate(ctx)
	os.Exit(code)
}

func newReview(t *testing.T, bookID string) review.Review {
	t.Helper()
	now := time.Now().UTC().Truncate(time.Microsecond)
	return review.Review{
		ID:        uuid.Must(uuid.NewV7()),
		BookID:    bookID,
		Text:      "A great collection of stories.",
		Score:     9,
		Status:    review.StatusProcessing,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func mustExec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := testDB.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func TestCreateReviewSavesReviewBookAndOutboxTogether(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL100W")

	if err := store.CreateReview(ctx, r); err != nil {
		t.Fatalf("CreateReview: %v", err)
	}

	got, err := store.GetReview(ctx, r.ID)
	if err != nil {
		t.Fatalf("GetReview: %v", err)
	}
	if got.ID != r.ID || got.BookID != "OL100W" || got.Text != r.Text || got.Score != 9 ||
		got.Status != review.StatusProcessing || !got.CreatedAt.Equal(r.CreatedAt) {
		t.Errorf("stored review = %+v, want %+v", got, r)
	}
	if got.Book.Title != "" || got.Book.Authors != nil {
		t.Errorf("a new book must be an empty placeholder, got %+v", got.Book)
	}

	var messageType, payload string
	err = testDB.QueryRowContext(context.Background(), `SELECT message_type, payload FROM outbox_messages
		WHERE JSON_VALUE(payload, '$.review_id') = ?`, r.ID.String()).Scan(&messageType, &payload)
	if err != nil {
		t.Fatalf("outbox row: %v", err)
	}
	var body map[string]string
	json.Unmarshal([]byte(payload), &body)
	if messageType != "EnrichReview" || body["openlibrary_work_id"] != "OL100W" {
		t.Errorf("outbox row = %s %s", messageType, payload)
	}
}

func TestCreateReviewForAnAlreadyKnownBook(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	if err := store.CreateReview(ctx, newReview(t, "OL101W")); err != nil {
		t.Fatalf("first review: %v", err)
	}
	if err := store.CreateReview(ctx, newReview(t, "OL101W")); err != nil {
		t.Fatalf("second review of the same book: %v", err)
	}
	var books int
	testDB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM cached_books WHERE openlibrary_work_id = 'OL101W'`).Scan(&books)
	if books != 1 {
		t.Errorf("found %d rows for the book, want 1", books)
	}
}

func TestCreateReviewIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL102W")
	r.Score = 11 // rejected by the CHECK constraint, after the book row was inserted

	if err := store.CreateReview(ctx, r); err == nil {
		t.Fatal("want an error for an invalid score")
	}
	var books, messages int
	testDB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM cached_books WHERE openlibrary_work_id = 'OL102W'`).Scan(&books)
	testDB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM outbox_messages WHERE JSON_VALUE(payload, '$.review_id') = ?`, r.ID.String()).Scan(&messages)
	if books != 0 || messages != 0 {
		t.Errorf("after a failed transaction: %d book rows and %d outbox rows, want none", books, messages)
	}
}

func TestBookIsKnown(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	if err := store.CreateReview(ctx, newReview(t, "OL103W")); err != nil {
		t.Fatal(err)
	}

	check := func(want bool, situation string) {
		t.Helper()
		known, err := store.BookIsKnown(ctx, "OL103W")
		if err != nil {
			t.Fatalf("BookIsKnown: %v", err)
		}
		if known != want {
			t.Errorf("%s: BookIsKnown = %v, want %v", situation, known, want)
		}
	}
	check(false, "placeholder")
	mustExec(t, `UPDATE cached_books SET title = 'T', enriched_at = UTC_TIMESTAMP(6) WHERE openlibrary_work_id = 'OL103W'`)
	check(true, "enriched")
	mustExec(t, `UPDATE cached_books SET unavailable_at = UTC_TIMESTAMP(6) WHERE openlibrary_work_id = 'OL103W'`)
	check(false, "no longer on Open Library")

	if known, err := store.BookIsKnown(ctx, "OL999999W"); err != nil || known {
		t.Errorf("never seen book: known=%v err=%v", known, err)
	}
}

func TestGetReviewWithBookData(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL104W")
	if err := store.CreateReview(ctx, r); err != nil {
		t.Fatal(err)
	}
	mustExec(t, `UPDATE cached_books SET title = 'The Adventures of Sherlock Holmes',
		authors = '[{"name": "Arthur Conan Doyle", "birth_date": "22 May 1859", "death_date": "7 July 1930"}]',
		subjects = '["Detective stories", "Fiction"]', description = 'Twelve stories.',
		cover_url = 'https://covers.openlibrary.org/b/id/1-M.jpg', enriched_at = UTC_TIMESTAMP(6)
		WHERE openlibrary_work_id = 'OL104W'`)
	mustExec(t, `UPDATE book_reviews SET status = 'COMPLETED' WHERE id = ?`, r.ID.String())

	got, err := store.GetReview(ctx, r.ID)
	if err != nil {
		t.Fatalf("GetReview: %v", err)
	}
	want := review.Book{
		Title:       "The Adventures of Sherlock Holmes",
		Authors:     []review.Author{{Name: "Arthur Conan Doyle", BirthDate: "22 May 1859", DeathDate: "7 July 1930"}},
		Subjects:    []string{"Detective stories", "Fiction"},
		Description: "Twelve stories.",
		CoverURL:    "https://covers.openlibrary.org/b/id/1-M.jpg",
	}
	if got.Status != review.StatusCompleted || got.Book.Title != want.Title || got.Book.Authors[0] != want.Authors[0] ||
		len(got.Book.Subjects) != 2 || got.Book.Description != want.Description || got.Book.CoverURL != want.CoverURL {
		t.Errorf("got %+v, want status COMPLETED and book %+v", got, want)
	}
}

func TestUpdateReviewKeepsTheStatus(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL105W")
	if err := store.CreateReview(ctx, r); err != nil {
		t.Fatal(err)
	}
	mustExec(t, `UPDATE book_reviews SET status = 'COMPLETED' WHERE id = ?`, r.ID.String())

	later := r.UpdatedAt.Add(time.Minute)
	if err := store.UpdateReview(ctx, r.ID, "Even better", 10, later); err != nil {
		t.Fatalf("UpdateReview: %v", err)
	}
	got, _ := store.GetReview(ctx, r.ID)
	if got.Text != "Even better" || got.Score != 10 || !got.UpdatedAt.Equal(later) || got.Status != review.StatusCompleted {
		t.Errorf("after update: %+v", got)
	}

	if err := store.UpdateReview(ctx, r.ID, "Even better", 10, later); err != nil {
		t.Errorf("an update that changes nothing must still succeed, got %v", err)
	}
	if err := store.UpdateReview(ctx, uuid.Must(uuid.NewV7()), "x", 5, later); !errors.Is(err, review.ErrNotFound) {
		t.Errorf("unknown review: want ErrNotFound, got %v", err)
	}
}

func TestDeleteReview(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL106W")
	if err := store.CreateReview(ctx, r); err != nil {
		t.Fatal(err)
	}

	if err := store.DeleteReview(ctx, r.ID); err != nil {
		t.Fatalf("DeleteReview: %v", err)
	}
	if _, err := store.GetReview(ctx, r.ID); !errors.Is(err, review.ErrNotFound) {
		t.Errorf("GetReview after delete: want ErrNotFound, got %v", err)
	}
	if err := store.DeleteReview(ctx, r.ID); !errors.Is(err, review.ErrNotFound) {
		t.Errorf("second delete: want ErrNotFound, got %v", err)
	}

	// The task stays in the outbox: the enricher will find no review and drop it.
	var messages int
	testDB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM outbox_messages WHERE JSON_VALUE(payload, '$.review_id') = ?`, r.ID.String()).Scan(&messages)
	if messages != 1 {
		t.Errorf("outbox rows after delete = %d, want 1", messages)
	}
}

func TestUnreachableDatabaseIsReportedAsUnavailable(t *testing.T) {
	db, err := Open(Config{Host: "127.0.0.1", Port: "1", Name: "x", User: "x", Password: "x", MaxOpenConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := NewStore(db)

	if _, err := store.GetReview(context.Background(), uuid.Must(uuid.NewV7())); !errors.Is(err, ErrUnavailable) {
		t.Errorf("GetReview: want ErrUnavailable, got %v", err)
	}
	if err := store.Ping(context.Background()); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Ping: want ErrUnavailable, got %v", err)
	}
}
