package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"book-review-api/internal/review"
)

type fakeStore struct {
	knownBooks   map[string]bool
	pendingBooks int
	reviews      map[uuid.UUID]review.Review
	err          error
}

func newFakeStore() *fakeStore {
	return &fakeStore{knownBooks: map[string]bool{}, reviews: map[uuid.UUID]review.Review{}}
}

func (f *fakeStore) BookIsKnown(_ context.Context, workID string) (bool, error) {
	return f.knownBooks[workID], f.err
}

func (f *fakeStore) PendingBooks(context.Context) (int, error) {
	return f.pendingBooks, f.err
}

func (f *fakeStore) CreateReview(_ context.Context, r review.Review) error {
	if f.err != nil {
		return f.err
	}
	f.reviews[r.ID] = r
	return nil
}

func (f *fakeStore) GetReview(_ context.Context, id uuid.UUID) (review.Review, error) {
	if f.err != nil {
		return review.Review{}, f.err
	}
	r, ok := f.reviews[id]
	if !ok {
		return review.Review{}, review.ErrNotFound
	}
	return r, nil
}

func (f *fakeStore) UpdateReview(_ context.Context, id uuid.UUID, text string, score int, updatedAt time.Time) error {
	r, ok := f.reviews[id]
	if !ok {
		return review.ErrNotFound
	}
	r.Text, r.Score, r.UpdatedAt = text, score, updatedAt
	f.reviews[id] = r
	return nil
}

func (f *fakeStore) DeleteReview(_ context.Context, id uuid.UUID) error {
	if _, ok := f.reviews[id]; !ok {
		return review.ErrNotFound
	}
	delete(f.reviews, id)
	return nil
}

const maxPending = 10

type fakeBooks struct {
	exists bool
	err    error
	calls  int
}

func (f *fakeBooks) WorkExists(context.Context, string) (bool, error) {
	f.calls++
	return f.exists, f.err
}

func TestCreateWithAKnownBookDoesNotCallOpenLibrary(t *testing.T) {
	store := newFakeStore()
	store.knownBooks["OL262421W"] = true
	books := &fakeBooks{}
	svc := New(store, books, maxPending)

	r, err := svc.Create(context.Background(), "OL262421W", "  Great stories \n", 9)
	require.NoError(t, err)
	assert.Equal(t, 0, books.calls, "Open Library calls")
	assert.Equal(t, review.StatusProcessing, r.Status)
	assert.Equal(t, "Great stories", r.Text)
	assert.Equal(t, uuid.Version(7), r.ID.Version())
	assert.Contains(t, store.reviews, r.ID, "the review must be saved")
}

func TestCreateWithANewBookChecksOpenLibrary(t *testing.T) {
	store := newFakeStore()
	books := &fakeBooks{exists: true}
	svc := New(store, books, maxPending)

	_, err := svc.Create(context.Background(), "OL262421W", "Great", 9)
	require.NoError(t, err)
	assert.Equal(t, 1, books.calls, "Open Library calls")
}

func TestCreateRejectsABookThatDoesNotExist(t *testing.T) {
	store := newFakeStore()
	svc := New(store, &fakeBooks{exists: false}, maxPending)

	_, err := svc.Create(context.Background(), "OL1W", "Great", 9)
	assertInvalidFields(t, err, "id")
	assert.Empty(t, store.reviews, "a review for a missing book must not be saved")
}

func TestCreateValidatesBeforeCallingAnything(t *testing.T) {
	store := newFakeStore()
	books := &fakeBooks{exists: true}
	svc := New(store, books, maxPending)

	_, err := svc.Create(context.Background(), "OL7353617M", "   ", 0)
	assertInvalidFields(t, err, "id", "review", "score")
	assert.Equal(t, 0, books.calls, "Open Library must not be called for an invalid request")
}

// busy is an error meaning Open Library works but cannot be asked right now.
type busy struct{}

func (busy) Error() string { return "open library busy" }
func (busy) IsBusy() bool  { return true }

func TestCreateAcceptsANewBookWhenOpenLibraryIsBusy(t *testing.T) {
	store := newFakeStore()
	store.pendingBooks = maxPending - 1
	svc := New(store, &fakeBooks{err: busy{}}, maxPending)

	r, err := svc.Create(context.Background(), "OL1W", "Great", 9)
	require.NoError(t, err)
	assert.Equal(t, review.StatusProcessing, r.Status)
	assert.Contains(t, store.reviews, r.ID, "the enricher checks the book later")
}

func TestCreateRefusesANewBookWhenTooManyAreWaiting(t *testing.T) {
	store := newFakeStore()
	store.pendingBooks = maxPending
	svc := New(store, &fakeBooks{err: busy{}}, maxPending)

	_, err := svc.Create(context.Background(), "OL1W", "Great", 9)
	assert.ErrorIs(t, err, ErrTooManyPendingBooks)
	assert.Empty(t, store.reviews)
}

func TestCreateRefusesANewBookWhenOpenLibraryIsFailing(t *testing.T) {
	openLibraryDown := errors.New("open library down")
	store := newFakeStore()
	svc := New(store, &fakeBooks{err: openLibraryDown}, maxPending)

	_, err := svc.Create(context.Background(), "OL1W", "Great", 9)
	assert.ErrorIs(t, err, openLibraryDown)
	assert.Empty(t, store.reviews, "a book that cannot be checked must not be saved")
}

func TestCreateIgnoresTheCapWhenOpenLibraryAnswers(t *testing.T) {
	store := newFakeStore()
	store.pendingBooks = maxPending
	svc := New(store, &fakeBooks{exists: true}, maxPending)

	_, err := svc.Create(context.Background(), "OL1W", "Great", 9)
	require.NoError(t, err)
	assert.Len(t, store.reviews, 1)
}

func TestCreateSavesNothingWhenTheClientHasGone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	store := newFakeStore()
	svc := New(store, &fakeBooks{err: busy{}}, maxPending)

	_, err := svc.Create(ctx, "OL1W", "Great", 9)
	assert.ErrorIs(t, err, busy{})
	assert.Empty(t, store.reviews)
}

func TestUpdate(t *testing.T) {
	store := newFakeStore()
	svc := New(store, &fakeBooks{}, maxPending)
	created := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	id := uuid.Must(uuid.NewV7())
	store.reviews[id] = review.Review{ID: id, BookID: "OL1W", Text: "Good", Score: 6, Status: review.StatusProcessing, UpdatedAt: created}
	svc.now = func() time.Time { return created.Add(time.Hour) }

	got, err := svc.Update(context.Background(), id, "OL1W", " Better ", 8)
	require.NoError(t, err)
	assert.Equal(t, "Better", got.Text)
	assert.Equal(t, 8, got.Score)
	assert.Equal(t, created.Add(time.Hour), got.UpdatedAt)
	assert.Equal(t, review.StatusProcessing, got.Status)

	_, err = svc.Update(context.Background(), id, "", "Without the book ID", 8)
	assert.NoError(t, err, "the book ID is optional in an update")

	_, err = svc.Update(context.Background(), id, "OL2W", "Other book", 8)
	assertInvalidFields(t, err, "id")

	_, err = svc.Update(context.Background(), uuid.Must(uuid.NewV7()), "", "x", 5)
	assert.ErrorIs(t, err, review.ErrNotFound)

	_, err = svc.Update(context.Background(), id, "", "", 11)
	assertInvalidFields(t, err, "review", "score")
}

func TestDelete(t *testing.T) {
	store := newFakeStore()
	svc := New(store, &fakeBooks{}, maxPending)
	id := uuid.Must(uuid.NewV7())
	store.reviews[id] = review.Review{ID: id}

	require.NoError(t, svc.Delete(context.Background(), id))
	assert.ErrorIs(t, svc.Delete(context.Background(), id), review.ErrNotFound, "second delete")
}

// assertInvalidFields checks that err is a validation error naming exactly these fields.
func assertInvalidFields(t *testing.T, err error, want ...string) {
	t.Helper()
	var validationErr *review.ValidationError
	require.ErrorAs(t, err, &validationErr)
	var got []string
	for _, f := range validationErr.Fields {
		got = append(got, f.Field)
	}
	assert.Equal(t, want, got)
}
