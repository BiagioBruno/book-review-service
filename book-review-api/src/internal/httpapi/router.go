// Package httpapi exposes the service over HTTP.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"book-review-api/internal/openlibrary"
	"book-review-api/internal/review"
)

type ReviewService interface {
	Create(ctx context.Context, bookID, text string, score int) (review.Review, error)
	Get(ctx context.Context, id uuid.UUID) (review.Review, error)
	Update(ctx context.Context, id uuid.UUID, bookID, text string, score int) (review.Review, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type BookSearcher interface {
	Search(ctx context.Context, query string, page int) (openlibrary.SearchResult, error)
}

type HealthChecker interface {
	Ping(ctx context.Context) error
}

type handler struct {
	reviews ReviewService
	books   BookSearcher
	db      HealthChecker
	broker  HealthChecker
	logger  *slog.Logger
}

func NewRouter(reviews ReviewService, books BookSearcher, db, broker HealthChecker, logger *slog.Logger) http.Handler {
	h := &handler{reviews: reviews, books: books, db: db, broker: broker, logger: logger}

	router := gin.New()
	router.Use(assignRequestID(), h.logRequests(), h.recoverPanics())
	router.GET("/book/search", h.searchBooks)
	router.POST("/review", h.createReview)
	router.GET("/review/:id", h.getReview)
	router.PUT("/review/:id", h.updateReview)
	router.DELETE("/review/:id", h.deleteReview)
	router.GET("/healthz", h.health)
	router.NoRoute(func(c *gin.Context) {
		writeProblem(c, problem{Status: http.StatusNotFound, Detail: "There is no such resource."})
	})
	return router
}

const requestIDKey = "request_id"

// A client-supplied ID ends up in the logs, so only short, plain values are accepted.
var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

func assignRequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if !validRequestID.MatchString(id) {
			id = uuid.NewString()
		}
		c.Set(requestIDKey, id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

func (h *handler) logRequests() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		h.requestLogger(c).Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
		)
	}
}

// recoverPanics turns a panic into a 500, so one bad request cannot stop the server.
func (h *handler) recoverPanics() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				h.requestLogger(c).Error("panic while serving the request",
					"panic", recovered, "stack", string(debug.Stack()))
				writeProblem(c, problem{Status: http.StatusInternalServerError, Detail: "An unexpected error occurred."})
			}
		}()
		c.Next()
	}
}

func (h *handler) requestLogger(c *gin.Context) *slog.Logger {
	return h.logger.With(requestIDKey, c.GetString(requestIDKey))
}
