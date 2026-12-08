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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	_, err := testDB.ExecContext(ctx, `
		INSERT INTO cached_books (openlibrary_work_id, created_at) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE openlibrary_work_id = openlibrary_work_id`, workID, now)
	require.NoError(t, err)
	_, err = testDB.ExecContext(ctx, `
		INSERT INTO book_reviews (id, openlibrary_work_id, review_text, score, status, created_at, updated_at)
		VALUES (?, ?, 'Great', 9, 'PROCESSING', ?, ?)`, task.ReviewID.String(), workID, now, now)
	require.NoError(t, err)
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
	err := testDB.QueryRowContext(context.Background(),
		`SELECT status, review_text, score, failure_reason FROM book_reviews WHERE id = ?`, id.String()).
		Scan(&r.status, &r.text, &r.score, &r.failureReason)
	require.NoError(t, err)
	return r
}

func TestCompleteReviewSavesTheBook(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	task := newReview(t, newWorkID())

	processing, err := store.ReviewIsProcessing(ctx, task.ReviewID)
	require.NoError(t, err)
	require.True(t, processing)
	cached, err := store.CachedBook(ctx, task.WorkID)
	require.NoError(t, err)
	require.Equal(t, enrichment.CachedBook{}, cached, "a placeholder")

	book := &enrichment.Book{
		Title:       "The Adventures of Sherlock Holmes",
		Authors:     []enrichment.Author{{Name: "Arthur Conan Doyle", BirthDate: "1859-05-22", DeathDate: "1930-07-07"}},
		Subjects:    []string{"Detective", "Fiction"},
		Description: strings.Repeat("é", 20000), // longer than the column: cut, not rejected
		CoverURL:    "https://covers.openlibrary.org/b/id/1-M.jpg",
	}
	completed, err := store.CompleteReview(ctx, task, book, now)
	require.NoError(t, err)
	require.True(t, completed)

	// Completed, with text and score untouched.
	assert.Equal(t, storedReview{status: "COMPLETED", text: "Great", score: 9}, reviewRow(t, task.ReviewID))
	var title, authors, subjects, description string
	err = testDB.QueryRowContext(ctx, `SELECT title, authors, subjects, description FROM cached_books WHERE openlibrary_work_id = ?`, task.WorkID).
		Scan(&title, &authors, &subjects, &description)
	require.NoError(t, err)
	assert.Equal(t, book.Title, title)
	// The API reads authors with these field names.
	assert.JSONEq(t, `[{"name":"Arthur Conan Doyle","birth_date":"1859-05-22","death_date":"1930-07-07"}]`, authors)
	assert.JSONEq(t, `["Detective","Fiction"]`, subjects)
	assert.Equal(t, maxDescription, len([]rune(description)), "a description longer than the column is cut")
	cached, err = store.CachedBook(ctx, task.WorkID)
	require.NoError(t, err)
	assert.Equal(t, enrichment.CachedBook{EnrichedAt: now}, cached)

	// The same task again: nothing changes.
	completed, err = store.CompleteReview(ctx, task, nil, now)
	require.NoError(t, err)
	assert.False(t, completed, "second CompleteReview")
	processing, err = store.ReviewIsProcessing(ctx, task.ReviewID)
	require.NoError(t, err)
	assert.False(t, processing, "a completed review is no longer processing")
}

func TestFailReviewMarksTheBookUnavailable(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	task := newReview(t, newWorkID())

	failed, err := store.FailReview(ctx, task, enrichment.BookUnavailableReason, now)
	require.NoError(t, err)
	require.True(t, failed)
	r := reviewRow(t, task.ReviewID)
	assert.Equal(t, "FAILED", r.status)
	assert.Equal(t, enrichment.BookUnavailableReason, r.failureReason.String)
	cached, err := store.CachedBook(ctx, task.WorkID)
	require.NoError(t, err)
	assert.True(t, cached.Unavailable, "the book must be marked unavailable")

	// The book comes back: a new review completes it and clears the mark.
	again := newReview(t, task.WorkID)
	_, err = store.CompleteReview(ctx, again, &enrichment.Book{Title: "Back", Authors: []enrichment.Author{}, Subjects: []string{}}, now)
	require.NoError(t, err)
	cached, err = store.CachedBook(ctx, task.WorkID)
	require.NoError(t, err)
	assert.False(t, cached.Unavailable, "a book fetched again is available")
	assert.Equal(t, "FAILED", reviewRow(t, task.ReviewID).status, "the earlier failed review stays FAILED")
}

func TestDeletedReviewIsNotRecreated(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	task := newReview(t, newWorkID())
	_, err := testDB.ExecContext(ctx, `DELETE FROM book_reviews WHERE id = ?`, task.ReviewID.String())
	require.NoError(t, err)

	processing, err := store.ReviewIsProcessing(ctx, task.ReviewID)
	require.NoError(t, err)
	assert.False(t, processing)
	completed, err := store.CompleteReview(ctx, task, &enrichment.Book{Title: "T", Authors: []enrichment.Author{}, Subjects: []string{}}, now)
	require.NoError(t, err)
	assert.False(t, completed)
	failed, err := store.FailReview(ctx, task, "x", now)
	require.NoError(t, err)
	assert.False(t, failed)
	var n int
	require.NoError(t, testDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM book_reviews WHERE id = ?`, task.ReviewID.String()).Scan(&n))
	assert.Equal(t, 0, n, "the deleted review must not come back")
}

func TestUnknownBookIsNotAnError(t *testing.T) {
	cached, err := NewStore(testDB).CachedBook(context.Background(), "OL999999W")
	require.NoError(t, err)
	assert.Equal(t, enrichment.CachedBook{}, cached)
}
