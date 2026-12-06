//go:build integration

package storage

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"

	"book-review-enricher/internal/enrichment"
)

var testDB *sql.DB

func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := mariadb.Run(ctx, "mariadb:13.1.2",
		mariadb.WithDatabase("book_review"),
		mariadb.WithUsername("book_review"),
		mariadb.WithPassword("test"),
		mariadb.WithScripts("../../../../book-review-api/db/schema.sql"),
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

var (
	now        = time.Now().UTC().Truncate(time.Microsecond)
	lastWorkID atomic.Int64
)

// newWorkID returns a work ID no other test uses, so tests can run more than once.
func newWorkID() string {
	return fmt.Sprintf("OL%dW", lastWorkID.Add(1))
}

// newReview writes a placeholder book and a review in PROCESSING, as the API does.
func newReview(t *testing.T, workID string) enrichment.Task {
	t.Helper()
	ctx := context.Background()
	task := enrichment.Task{ReviewID: uuid.Must(uuid.NewV7()), WorkID: workID}
	if _, err := testDB.ExecContext(ctx, `
		INSERT INTO cached_books (openlibrary_work_id, created_at) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE openlibrary_work_id = openlibrary_work_id`, workID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := testDB.ExecContext(ctx, `
		INSERT INTO book_reviews (id, openlibrary_work_id, review_text, score, status, created_at, updated_at)
		VALUES (?, ?, 'Great', 9, 'PROCESSING', ?, ?)`, task.ReviewID.String(), workID, now, now); err != nil {
		t.Fatal(err)
	}
	return task
}

type storedReview struct {
	status, text  string
	score         int
	failureReason sql.NullString
}

func reviewRow(t *testing.T, id uuid.UUID) storedReview {
	t.Helper()
	var r storedReview
	if err := testDB.QueryRowContext(context.Background(),
		`SELECT status, review_text, score, failure_reason FROM book_reviews WHERE id = ?`, id.String()).
		Scan(&r.status, &r.text, &r.score, &r.failureReason); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestCompleteReviewSavesTheBook(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	task := newReview(t, newWorkID())

	if processing, err := store.ReviewIsProcessing(ctx, task.ReviewID); err != nil || !processing {
		t.Fatalf("ReviewIsProcessing = %v, %v", processing, err)
	}
	if cached, err := store.CachedBook(ctx, task.WorkID); err != nil || !cached.EnrichedAt.IsZero() || cached.Unavailable {
		t.Fatalf("placeholder = %+v, %v", cached, err)
	}

	book := &enrichment.Book{
		Title:       "The Adventures of Sherlock Holmes",
		Authors:     []enrichment.Author{{Name: "Arthur Conan Doyle", BirthDate: "1859-05-22", DeathDate: "1930-07-07"}},
		Subjects:    []string{"Detective", "Fiction"},
		Description: strings.Repeat("é", 20000), // longer than the column: cut, not rejected
		CoverURL:    "https://covers.openlibrary.org/b/id/1-M.jpg",
	}
	completed, err := store.CompleteReview(ctx, task, book, now)
	if err != nil || !completed {
		t.Fatalf("CompleteReview = %v, %v", completed, err)
	}

	if r := reviewRow(t, task.ReviewID); r.status != "COMPLETED" || r.text != "Great" || r.score != 9 {
		t.Errorf("review %+v: completed, text and score untouched", r)
	}
	var title, authors, subjects, description string
	testDB.QueryRowContext(ctx, `SELECT title, authors, subjects, description FROM cached_books WHERE openlibrary_work_id = ?`, task.WorkID).
		Scan(&title, &authors, &subjects, &description)
	// The API reads authors with these field names.
	if title != book.Title || authors != `[{"name":"Arthur Conan Doyle","birth_date":"1859-05-22","death_date":"1930-07-07"}]` ||
		subjects != `["Detective","Fiction"]` || len([]rune(description)) != maxDescription {
		t.Errorf("stored %q %s %s, description %d characters", title, authors, subjects, len([]rune(description)))
	}
	if cached, _ := store.CachedBook(ctx, task.WorkID); !cached.EnrichedAt.Equal(now) || cached.Unavailable {
		t.Errorf("cached book %+v, want enriched at %v", cached, now)
	}

	// The same task again: nothing changes.
	if completed, err := store.CompleteReview(ctx, task, nil, now); err != nil || completed {
		t.Errorf("second CompleteReview = %v, %v; want false, nil", completed, err)
	}
	if processing, _ := store.ReviewIsProcessing(ctx, task.ReviewID); processing {
		t.Error("a completed review is no longer processing")
	}
}

func TestFailReviewMarksTheBookUnavailable(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	task := newReview(t, newWorkID())

	failed, err := store.FailReview(ctx, task, enrichment.BookUnavailableReason, now)
	if err != nil || !failed {
		t.Fatalf("FailReview = %v, %v", failed, err)
	}
	if r := reviewRow(t, task.ReviewID); r.status != "FAILED" || r.failureReason.String != enrichment.BookUnavailableReason {
		t.Errorf("review %+v", r)
	}
	if cached, _ := store.CachedBook(ctx, task.WorkID); !cached.Unavailable {
		t.Error("the book must be marked unavailable")
	}

	// The book comes back: a new review completes it and clears the mark.
	again := newReview(t, task.WorkID)
	if _, err := store.CompleteReview(ctx, again, &enrichment.Book{Title: "Back", Authors: []enrichment.Author{}, Subjects: []string{}}, now); err != nil {
		t.Fatal(err)
	}
	if cached, _ := store.CachedBook(ctx, task.WorkID); cached.Unavailable {
		t.Error("a book fetched again is available")
	}
	if r := reviewRow(t, task.ReviewID); r.status != "FAILED" {
		t.Errorf("the earlier failed review must stay FAILED, got %s", r.status)
	}
}

func TestDeletedReviewIsNotRecreated(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	task := newReview(t, newWorkID())
	testDB.ExecContext(ctx, `DELETE FROM book_reviews WHERE id = ?`, task.ReviewID.String())

	if processing, err := store.ReviewIsProcessing(ctx, task.ReviewID); err != nil || processing {
		t.Errorf("ReviewIsProcessing = %v, %v", processing, err)
	}
	completed, err := store.CompleteReview(ctx, task, &enrichment.Book{Title: "T", Authors: []enrichment.Author{}, Subjects: []string{}}, now)
	if err != nil || completed {
		t.Errorf("CompleteReview = %v, %v; want false, nil", completed, err)
	}
	if failed, err := store.FailReview(ctx, task, "x", now); err != nil || failed {
		t.Errorf("FailReview = %v, %v; want false, nil", failed, err)
	}
	var n int
	testDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM book_reviews WHERE id = ?`, task.ReviewID.String()).Scan(&n)
	if n != 0 {
		t.Error("the deleted review came back")
	}
}

func TestUnknownBookIsNotAnError(t *testing.T) {
	cached, err := NewStore(testDB).CachedBook(context.Background(), "OL999999W")
	if err != nil || !cached.EnrichedAt.IsZero() {
		t.Errorf("CachedBook = %+v, %v", cached, err)
	}
}
