package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"book-review-api/internal/review"
)

type fakeStore struct {
	knownBooks map[string]bool
	reviews    map[uuid.UUID]review.Review
	err        error
}

func newFakeStore() *fakeStore {
	return &fakeStore{knownBooks: map[string]bool{}, reviews: map[uuid.UUID]review.Review{}}
}

func (f *fakeStore) BookIsKnown(_ context.Context, workID string) (bool, error) {
	return f.knownBooks[workID], f.err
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
	svc := New(store, books)

	r, err := svc.Create(context.Background(), "OL262421W", "  Great stories \n", 9)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if books.calls != 0 {
		t.Errorf("Open Library was called %d times, want 0", books.calls)
	}
	if r.Status != review.StatusProcessing || r.Text != "Great stories" || r.ID.Version() != 7 {
		t.Errorf("unexpected review: %+v", r)
	}
	if _, saved := store.reviews[r.ID]; !saved {
		t.Error("review was not saved")
	}
}

func TestCreateWithANewBookChecksOpenLibrary(t *testing.T) {
	store := newFakeStore()
	books := &fakeBooks{exists: true}
	svc := New(store, books)

	if _, err := svc.Create(context.Background(), "OL262421W", "Great", 9); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if books.calls != 1 {
		t.Errorf("Open Library was called %d times, want 1", books.calls)
	}
}

func TestCreateRejectsABookThatDoesNotExist(t *testing.T) {
	store := newFakeStore()
	svc := New(store, &fakeBooks{exists: false})

	_, err := svc.Create(context.Background(), "OL1W", "Great", 9)
	var validationErr *review.ValidationError
	if !errors.As(err, &validationErr) || validationErr.Fields[0].Field != "id" {
		t.Fatalf("want a validation error on id, got %v", err)
	}
	if len(store.reviews) != 0 {
		t.Error("a review for a missing book was saved")
	}
}

func TestCreateValidatesBeforeCallingAnything(t *testing.T) {
	store := newFakeStore()
	books := &fakeBooks{exists: true}
	svc := New(store, books)

	_, err := svc.Create(context.Background(), "OL7353617M", "   ", 0)
	var validationErr *review.ValidationError
	if !errors.As(err, &validationErr) || len(validationErr.Fields) != 3 {
		t.Fatalf("want three invalid fields, got %v", err)
	}
	if books.calls != 0 {
		t.Error("Open Library was called for an invalid request")
	}
}

func TestCreatePassesOnOpenLibraryErrors(t *testing.T) {
	openLibraryDown := errors.New("open library down")
	store := newFakeStore()
	svc := New(store, &fakeBooks{err: openLibraryDown})

	if _, err := svc.Create(context.Background(), "OL1W", "Great", 9); !errors.Is(err, openLibraryDown) {
		t.Errorf("want the Open Library error, got %v", err)
	}
	if len(store.reviews) != 0 {
		t.Error("review saved although the book could not be checked")
	}
}

func TestUpdate(t *testing.T) {
	store := newFakeStore()
	svc := New(store, &fakeBooks{})
	created := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	id := uuid.Must(uuid.NewV7())
	store.reviews[id] = review.Review{ID: id, BookID: "OL1W", Text: "Good", Score: 6, Status: review.StatusProcessing, UpdatedAt: created}
	svc.now = func() time.Time { return created.Add(time.Hour) }

	got, err := svc.Update(context.Background(), id, "OL1W", " Better ", 8)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got.Text != "Better" || got.Score != 8 || !got.UpdatedAt.Equal(created.Add(time.Hour)) || got.Status != review.StatusProcessing {
		t.Errorf("after update: %+v", got)
	}

	if _, err := svc.Update(context.Background(), id, "", "Without the book ID", 8); err != nil {
		t.Errorf("the book ID is optional in an update, got %v", err)
	}

	_, err = svc.Update(context.Background(), id, "OL2W", "Other book", 8)
	var validationErr *review.ValidationError
	if !errors.As(err, &validationErr) || validationErr.Fields[0].Field != "id" {
		t.Errorf("changing the book: want a validation error on id, got %v", err)
	}

	if _, err := svc.Update(context.Background(), uuid.Must(uuid.NewV7()), "", "x", 5); !errors.Is(err, review.ErrNotFound) {
		t.Errorf("unknown review: want ErrNotFound, got %v", err)
	}

	if _, err := svc.Update(context.Background(), id, "", "", 11); !errors.As(err, &validationErr) || len(validationErr.Fields) != 2 {
		t.Errorf("invalid content: want two invalid fields, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	store := newFakeStore()
	svc := New(store, &fakeBooks{})
	id := uuid.Must(uuid.NewV7())
	store.reviews[id] = review.Review{ID: id}

	if err := svc.Delete(context.Background(), id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := svc.Delete(context.Background(), id); !errors.Is(err, review.ErrNotFound) {
		t.Errorf("second delete: want ErrNotFound, got %v", err)
	}
}
