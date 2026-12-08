// Package enrichment decides how to complete a review: with the stored copy of
// the book, with fresh data from Open Library, or not yet. It knows nothing
// about RabbitMQ.
package enrichment

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// ErrBookNotFound means Open Library says the book does not exist, or no longer does.
var ErrBookNotFound = errors.New("book not found on open library")

// ErrNeedsFetch means the review can be completed only with data from Open Library.
var ErrNeedsFetch = errors.New("the book must be fetched from open library")

// BookUnavailableReason is shown to the client of a FAILED review.
const BookUnavailableReason = "book not found on Open Library"

type Task struct {
	ReviewID uuid.UUID
	WorkID   string
}

type Book struct {
	Title       string
	Authors     []Author
	Subjects    []string
	Description string
	CoverURL    string
}

type Author struct {
	Name      string `json:"name"`
	BirthDate string `json:"birth_date"`
	DeathDate string `json:"death_date"`
}

// CachedBook is what the database knows about a book. EnrichedAt is zero when
// its data has never been fetched.
type CachedBook struct {
	EnrichedAt  time.Time
	Unavailable bool
}

type Store interface {
	ReviewIsProcessing(ctx context.Context, reviewID uuid.UUID) (bool, error)
	CachedBook(ctx context.Context, workID string) (CachedBook, error)
	// CompleteReview saves the book, when given, and completes the review if it
	// is still processing. It reports whether the review was completed.
	CompleteReview(ctx context.Context, task Task, book *Book, now time.Time) (bool, error)
	// FailReview marks the book as unavailable and fails the review if it is still processing.
	FailReview(ctx context.Context, task Task, reason string, now time.Time) (bool, error)
}

type BookFetcher interface {
	FetchBook(ctx context.Context, workID string) (Book, error)
}

type Service struct {
	store    Store
	books    BookFetcher
	cacheTTL time.Duration
	logger   *slog.Logger
	now      func() time.Time
}

func New(store Store, books BookFetcher, cacheTTL time.Duration, logger *slog.Logger) *Service {
	return &Service{store: store, books: books, cacheTTL: cacheTTL, logger: logger, now: time.Now}
}

// Enrich completes or fails the review, fetching the book from Open Library if
// needed. An error means the problem is temporary and the task should be tried
// again later.
func (s *Service) Enrich(ctx context.Context, task Task) error {
	return s.enrich(ctx, task, true)
}

// EnrichFromCopy completes the review with the stored copy of the book. When the
// book must be fetched first it does nothing and returns ErrNeedsFetch, so the
// task can be passed on to the workers that call Open Library.
func (s *Service) EnrichFromCopy(ctx context.Context, task Task) error {
	return s.enrich(ctx, task, false)
}

func (s *Service) enrich(ctx context.Context, task Task, mayFetch bool) error {
	log := s.logger.With("review_id", task.ReviewID, "work_id", task.WorkID)

	// A cheap check first: deleted reviews and duplicate tasks need no Open Library call.
	processing, err := s.store.ReviewIsProcessing(ctx, task.ReviewID)
	if err != nil {
		return err
	}
	if !processing {
		log.Info("review deleted or already processed, nothing to do")
		return nil
	}

	cached, err := s.store.CachedBook(ctx, task.WorkID)
	if err != nil {
		return err
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	hasCopy := !cached.EnrichedAt.IsZero() && !cached.Unavailable
	if hasCopy && now.Sub(cached.EnrichedAt) < s.cacheTTL {
		return s.complete(ctx, log, task, nil, now)
	}
	if !mayFetch {
		return ErrNeedsFetch
	}

	book, err := s.books.FetchBook(ctx, task.WorkID)
	switch {
	case errors.Is(err, ErrBookNotFound):
		failed, err := s.store.FailReview(ctx, task, BookUnavailableReason, now)
		if err != nil {
			return err
		}
		if failed {
			log.Info("review failed: the book is not on Open Library")
		}
		return nil
	case err != nil && hasCopy:
		// An old copy is better than keeping the review waiting.
		log.Warn("cannot refresh the book, using the stored copy", "error", err)
		return s.complete(ctx, log, task, nil, now)
	case err != nil:
		return err
	}
	return s.complete(ctx, log, task, &book, now)
}

func (s *Service) complete(ctx context.Context, log *slog.Logger, task Task, book *Book, now time.Time) error {
	completed, err := s.store.CompleteReview(ctx, task, book, now)
	if err != nil {
		return err
	}
	if completed {
		log.Info("review completed", "book_fetched", book != nil)
	} else {
		// Deleted or completed by someone else while the book was being fetched.
		log.Info("review deleted or already processed, nothing to do")
	}
	return nil
}
