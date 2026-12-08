// Package service implements the review use cases.
package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"book-review-api/internal/review"
)

// ErrTooManyPendingBooks means too many new books are waiting for Open Library,
// so a review of one more cannot be accepted now.
var ErrTooManyPendingBooks = errors.New("too many books waiting for open library")

type ReviewStore interface {
	BookIsKnown(ctx context.Context, workID string) (bool, error)
	PendingBooks(ctx context.Context) (int, error)
	CreateReview(ctx context.Context, r review.Review) error
	GetReview(ctx context.Context, id uuid.UUID) (review.Review, error)
	UpdateReview(ctx context.Context, id uuid.UUID, text string, score int, updatedAt time.Time) error
	DeleteReview(ctx context.Context, id uuid.UUID) error
}

type BookChecker interface {
	WorkExists(ctx context.Context, workID string) (bool, error)
}

// busyError is an error of the BookChecker meaning that Open Library works but
// cannot be asked right now, so the check can be left to the enricher.
type busyError interface {
	IsBusy() bool
}

type Service struct {
	store           ReviewStore
	books           BookChecker
	maxPendingBooks int
	now             func() time.Time
}

// New builds the service. maxPendingBooks caps the new books that may wait to be
// checked by the enricher because Open Library was busy when their review arrived.
func New(store ReviewStore, books BookChecker, maxPendingBooks int) *Service {
	return &Service{store: store, books: books, maxPendingBooks: maxPendingBooks, now: time.Now}
}

// Create validates and saves a new review. The book data is added later by the enricher.
func (s *Service) Create(ctx context.Context, bookID, text string, score int) (review.Review, error) {
	text = strings.TrimSpace(text) // surrounding whitespace does not count as content
	if err := review.ValidateNew(bookID, text, score); err != nil {
		return review.Review{}, err
	}
	if err := s.checkBookExists(ctx, bookID); err != nil {
		return review.Review{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return review.Review{}, err
	}
	now := s.timestamp()
	r := review.Review{
		ID:        id,
		BookID:    bookID,
		Text:      text,
		Score:     score,
		Status:    review.StatusProcessing,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateReview(ctx, r); err != nil {
		return review.Review{}, err
	}
	return r, nil
}

// checkBookExists asks Open Library only for books not already stored. When
// Open Library works but is too busy to be asked now, the review is accepted
// and the enricher checks the book later, unless too many books are already
// waiting. When Open Library is failing, the book cannot be checked: the error
// is returned and nothing is saved.
func (s *Service) checkBookExists(ctx context.Context, bookID string) error {
	known, err := s.store.BookIsKnown(ctx, bookID)
	if err != nil || known {
		return err
	}
	exists, err := s.books.WorkExists(ctx, bookID)
	switch {
	case err != nil && ctx.Err() == nil && isBusy(err):
		return s.checkLater(ctx)
	case err != nil:
		return err
	case !exists:
		return review.NewValidationError("id", "no Open Library work with this ID")
	}
	return nil
}

func isBusy(err error) bool {
	var busy busyError
	return errors.As(err, &busy) && busy.IsBusy()
}

// checkLater allows one more pending book while there are fewer than the cap.
// Two requests at the same moment can both pass: the cap is a limit, not an exact count.
func (s *Service) checkLater(ctx context.Context) error {
	pending, err := s.store.PendingBooks(ctx)
	if err != nil {
		return err
	}
	if pending >= s.maxPendingBooks {
		return ErrTooManyPendingBooks
	}
	return nil
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (review.Review, error) {
	return s.store.GetReview(ctx, id)
}

// Update replaces the text and the score. bookID is optional, but the book of a review cannot change.
func (s *Service) Update(ctx context.Context, id uuid.UUID, bookID, text string, score int) (review.Review, error) {
	text = strings.TrimSpace(text)
	if err := review.ValidateContent(text, score); err != nil {
		return review.Review{}, err
	}
	current, err := s.store.GetReview(ctx, id)
	if err != nil {
		return review.Review{}, err
	}
	if bookID != "" && bookID != current.BookID {
		return review.Review{}, review.NewValidationError("id", "the book of a review cannot be changed")
	}
	if err := s.store.UpdateReview(ctx, id, text, score, s.timestamp()); err != nil {
		return review.Review{}, err
	}
	return s.store.GetReview(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.DeleteReview(ctx, id)
}

// timestamp matches what the database stores: UTC, to the microsecond.
func (s *Service) timestamp() time.Time {
	return s.now().UTC().Truncate(time.Microsecond)
}
