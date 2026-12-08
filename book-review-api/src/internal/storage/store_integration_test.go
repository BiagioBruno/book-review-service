//go:build integration

package storage

import (
	"context"
	"database/sql"
	"log"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	_, err := testDB.ExecContext(context.Background(), query, args...)
	require.NoError(t, err, query)
}

func count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, testDB.QueryRowContext(context.Background(), query, args...).Scan(&n), query)
	return n
}

func TestCreateReviewSavesReviewBookAndOutboxTogether(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL100W")

	require.NoError(t, store.CreateReview(ctx, r))

	got, err := store.GetReview(ctx, r.ID)
	require.NoError(t, err)
	// The book is still an empty placeholder.
	assert.Equal(t, r, got)

	var messageType, payload string
	err = testDB.QueryRowContext(context.Background(), `SELECT message_type, payload FROM outbox_messages
		WHERE JSON_VALUE(payload, '$.review_id') = ?`, r.ID.String()).Scan(&messageType, &payload)
	require.NoError(t, err, "outbox row")
	assert.Equal(t, "EnrichReview", messageType)
	assert.JSONEq(t, `{"review_id": "`+r.ID.String()+`", "openlibrary_work_id": "OL100W"}`, payload)
}

func TestCreateReviewForAnAlreadyKnownBook(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	require.NoError(t, store.CreateReview(ctx, newReview(t, "OL101W")), "first review")
	require.NoError(t, store.CreateReview(ctx, newReview(t, "OL101W")), "second review of the same book")
	assert.Equal(t, 1, count(t, `SELECT COUNT(*) FROM cached_books WHERE openlibrary_work_id = 'OL101W'`), "rows for the book")
}

func TestCreateReviewIsAllOrNothing(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL102W")
	r.Score = 11 // rejected by the CHECK constraint, after the book row was inserted

	require.Error(t, store.CreateReview(ctx, r), "an invalid score must be rejected")
	// After a failed transaction nothing is left behind.
	assert.Equal(t, 0, count(t, `SELECT COUNT(*) FROM cached_books WHERE openlibrary_work_id = 'OL102W'`), "book rows")
	assert.Equal(t, 0, count(t, `SELECT COUNT(*) FROM outbox_messages WHERE JSON_VALUE(payload, '$.review_id') = ?`, r.ID.String()), "outbox rows")
}

func TestBookIsKnown(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	require.NoError(t, store.CreateReview(ctx, newReview(t, "OL103W")))

	check := func(want bool, situation string) {
		t.Helper()
		known, err := store.BookIsKnown(ctx, "OL103W")
		require.NoError(t, err)
		assert.Equal(t, want, known, situation)
	}
	check(false, "placeholder")
	mustExec(t, `UPDATE cached_books SET title = 'T', enriched_at = UTC_TIMESTAMP(6) WHERE openlibrary_work_id = 'OL103W'`)
	check(true, "enriched")
	mustExec(t, `UPDATE cached_books SET unavailable_at = UTC_TIMESTAMP(6) WHERE openlibrary_work_id = 'OL103W'`)
	check(false, "no longer on Open Library")

	known, err := store.BookIsKnown(ctx, "OL999999W")
	require.NoError(t, err)
	assert.False(t, known, "never seen book")
}

func TestPendingBooks(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	pending := func() int {
		t.Helper()
		n, err := store.PendingBooks(ctx)
		require.NoError(t, err)
		return n
	}
	// Other tests share the database: compare with the count before.
	before := pending()

	require.NoError(t, store.CreateReview(ctx, newReview(t, "OL120W")))
	require.NoError(t, store.CreateReview(ctx, newReview(t, "OL120W")))
	assert.Equal(t, before+1, pending(), "one placeholder, however many reviews")

	mustExec(t, `UPDATE cached_books SET unavailable_at = UTC_TIMESTAMP(6) WHERE openlibrary_work_id = 'OL120W'`)
	assert.Equal(t, before, pending(), "not on Open Library")

	require.NoError(t, store.CreateReview(ctx, newReview(t, "OL121W")))
	mustExec(t, `UPDATE cached_books SET title = 'T', enriched_at = UTC_TIMESTAMP(6) WHERE openlibrary_work_id = 'OL121W'`)
	assert.Equal(t, before, pending(), "enriched")

	deleted := newReview(t, "OL122W")
	require.NoError(t, store.CreateReview(ctx, deleted))
	require.NoError(t, store.DeleteReview(ctx, deleted.ID))
	assert.Equal(t, before, pending(), "nobody waits for a book whose review was deleted")
}

func TestGetReviewWithBookData(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL104W")
	require.NoError(t, store.CreateReview(ctx, r))
	mustExec(t, `UPDATE cached_books SET title = 'The Adventures of Sherlock Holmes',
		authors = '[{"name": "Arthur Conan Doyle", "birth_date": "22 May 1859", "death_date": "7 July 1930"}]',
		subjects = '["Detective stories", "Fiction"]', description = 'Twelve stories.',
		cover_url = 'https://covers.openlibrary.org/b/id/1-M.jpg', enriched_at = UTC_TIMESTAMP(6)
		WHERE openlibrary_work_id = 'OL104W'`)
	mustExec(t, `UPDATE book_reviews SET status = 'COMPLETED' WHERE id = ?`, r.ID.String())

	got, err := store.GetReview(ctx, r.ID)
	require.NoError(t, err)
	assert.Equal(t, review.StatusCompleted, got.Status)
	assert.Equal(t, review.Book{
		Title:       "The Adventures of Sherlock Holmes",
		Authors:     []review.Author{{Name: "Arthur Conan Doyle", BirthDate: "22 May 1859", DeathDate: "7 July 1930"}},
		Subjects:    []string{"Detective stories", "Fiction"},
		Description: "Twelve stories.",
		CoverURL:    "https://covers.openlibrary.org/b/id/1-M.jpg",
	}, got.Book)
}

func TestUpdateReviewKeepsTheStatus(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL105W")
	require.NoError(t, store.CreateReview(ctx, r))
	mustExec(t, `UPDATE book_reviews SET status = 'COMPLETED' WHERE id = ?`, r.ID.String())

	later := r.UpdatedAt.Add(time.Minute)
	require.NoError(t, store.UpdateReview(ctx, r.ID, "Even better", 10, later))
	got, err := store.GetReview(ctx, r.ID)
	require.NoError(t, err)
	assert.Equal(t, "Even better", got.Text)
	assert.Equal(t, 10, got.Score)
	assert.Equal(t, later, got.UpdatedAt)
	assert.Equal(t, review.StatusCompleted, got.Status)

	assert.NoError(t, store.UpdateReview(ctx, r.ID, "Even better", 10, later), "an update that changes nothing must still succeed")
	assert.ErrorIs(t, store.UpdateReview(ctx, uuid.Must(uuid.NewV7()), "x", 5, later), review.ErrNotFound, "unknown review")
}

func TestDeleteReview(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testDB)
	r := newReview(t, "OL106W")
	require.NoError(t, store.CreateReview(ctx, r))

	require.NoError(t, store.DeleteReview(ctx, r.ID))
	_, err := store.GetReview(ctx, r.ID)
	assert.ErrorIs(t, err, review.ErrNotFound, "GetReview after delete")
	assert.ErrorIs(t, store.DeleteReview(ctx, r.ID), review.ErrNotFound, "second delete")

	// The task stays in the outbox: the enricher will find no review and drop it.
	assert.Equal(t, 1, count(t, `SELECT COUNT(*) FROM outbox_messages WHERE JSON_VALUE(payload, '$.review_id') = ?`, r.ID.String()), "outbox rows after delete")
}

func TestUnreachableDatabaseIsReportedAsUnavailable(t *testing.T) {
	db, err := Open(Config{Host: "127.0.0.1", Port: "1", Name: "x", User: "x", Password: "x", MaxOpenConns: 1})
	require.NoError(t, err)
	defer db.Close()
	store := NewStore(db)

	_, err = store.GetReview(context.Background(), uuid.Must(uuid.NewV7()))
	assert.ErrorIs(t, err, ErrUnavailable, "GetReview")
	assert.ErrorIs(t, store.Ping(context.Background()), ErrUnavailable, "Ping")
}
