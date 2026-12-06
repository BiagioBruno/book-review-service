package enrichment

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
)

var now = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

const ttl = 7 * 24 * time.Hour

type fakeStore struct {
	processing bool
	cached     CachedBook
	// stillProcessing is what the final update finds: false when the review
	// was deleted while the book was being fetched.
	stillProcessing bool
	err             error

	completedWith *Book
	completed     bool
	failedReason  string
}

func (f *fakeStore) ReviewIsProcessing(context.Context, uuid.UUID) (bool, error) {
	return f.processing, f.err
}

func (f *fakeStore) CachedBook(context.Context, string) (CachedBook, error) {
	return f.cached, f.err
}

func (f *fakeStore) CompleteReview(_ context.Context, _ Task, book *Book, _ time.Time) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	f.completed, f.completedWith = f.stillProcessing, book
	return f.stillProcessing, nil
}

func (f *fakeStore) FailReview(_ context.Context, _ Task, reason string, _ time.Time) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	f.failedReason = reason
	return f.stillProcessing, nil
}

type fakeBooks struct {
	book  Book
	err   error
	calls int
}

func (f *fakeBooks) FetchBook(context.Context, string) (Book, error) {
	f.calls++
	return f.book, f.err
}

func newService(store *fakeStore, books *fakeBooks) *Service {
	s := New(store, books, ttl, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.now = func() time.Time { return now }
	return s
}

var task = Task{ReviewID: uuid.Must(uuid.NewV7()), WorkID: "OL262421W"}

var (
	placeholder = CachedBook{}
	fresh       = CachedBook{EnrichedAt: now.Add(-time.Hour)}
	stale       = CachedBook{EnrichedAt: now.Add(-ttl - time.Hour)}
	unavailable = CachedBook{EnrichedAt: now.Add(-time.Hour), Unavailable: true}
)

var (
	errOpenLibraryDown = errors.New("open library did not answer in time")
	errDatabaseDown    = errors.New("database unavailable")
)

func TestEnrich(t *testing.T) {
	sherlock := Book{Title: "The Adventures of Sherlock Holmes"}
	tests := []struct {
		name      string
		cached    CachedBook
		fetched   Book
		fetchErr  error
		wantErr   error
		wantCalls int
		// What happened to the review: "completed with fresh data",
		// "completed from the cache", "failed" or "" (still processing).
		want string
	}{
		{"first review of a book", placeholder, sherlock, nil, nil, 1, "completed with fresh data"},
		{"fresh copy needs no call", fresh, Book{}, nil, nil, 0, "completed from the cache"},
		{"stale copy is refreshed", stale, sherlock, nil, nil, 1, "completed with fresh data"},
		{"stale copy is used when Open Library is down", stale, Book{}, errOpenLibraryDown, nil, 1, "completed from the cache"},
		{"unavailable book that came back", unavailable, sherlock, nil, nil, 1, "completed with fresh data"},
		{"book not found", placeholder, Book{}, ErrBookNotFound, nil, 1, "failed"},
		{"stale book removed from Open Library", stale, Book{}, ErrBookNotFound, nil, 1, "failed"},
		{"still unavailable", unavailable, Book{}, ErrBookNotFound, nil, 1, "failed"},
		// Nothing to show yet and the problem is temporary: try again later.
		{"no copy and Open Library down", placeholder, Book{}, errOpenLibraryDown, errOpenLibraryDown, 1, ""},
		{"unavailable book and Open Library down", unavailable, Book{}, errOpenLibraryDown, errOpenLibraryDown, 1, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{processing: true, stillProcessing: true, cached: tt.cached}
			books := &fakeBooks{book: tt.fetched, err: tt.fetchErr}

			err := newService(store, books).Enrich(context.Background(), task)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if books.calls != tt.wantCalls {
				t.Errorf("%d Open Library calls, want %d", books.calls, tt.wantCalls)
			}
			got := ""
			switch {
			case store.completed && store.completedWith != nil:
				got = "completed with fresh data"
				if store.completedWith.Title != tt.fetched.Title {
					t.Errorf("saved %+v, want %+v", store.completedWith, tt.fetched)
				}
			case store.completed:
				got = "completed from the cache"
			case store.failedReason != "":
				got = "failed"
				if store.failedReason != BookUnavailableReason {
					t.Errorf("reason = %q", store.failedReason)
				}
			}
			if got != tt.want {
				t.Errorf("review %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDeletedOrDuplicateTaskIsDroppedWithoutCalls(t *testing.T) {
	store := &fakeStore{processing: false}
	books := &fakeBooks{}
	if err := newService(store, books).Enrich(context.Background(), task); err != nil {
		t.Fatalf("err = %v, want nil: the task must be acknowledged", err)
	}
	if books.calls != 0 || store.completed || store.failedReason != "" {
		t.Errorf("calls %d, completed %v, failed %q: nothing should happen", books.calls, store.completed, store.failedReason)
	}
}

func TestReviewDeletedDuringTheFetchIsNotAnError(t *testing.T) {
	store := &fakeStore{processing: true, stillProcessing: false, cached: placeholder}
	books := &fakeBooks{book: Book{Title: "T"}}
	if err := newService(store, books).Enrich(context.Background(), task); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}

func TestDatabaseErrorsAreTemporary(t *testing.T) {
	store := &fakeStore{err: errDatabaseDown}
	if err := newService(store, &fakeBooks{}).Enrich(context.Background(), task); !errors.Is(err, errDatabaseDown) {
		t.Errorf("err = %v, want the database error so the task is retried", err)
	}
}
