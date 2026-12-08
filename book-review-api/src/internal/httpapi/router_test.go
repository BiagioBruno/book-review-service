package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"book-review-api/internal/openlibrary"
	"book-review-api/internal/review"
	"book-review-api/internal/service"
	"book-review-api/internal/storage"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type fakeReviews struct {
	review review.Review
	err    error
	panics bool
}

func (f *fakeReviews) Create(_ context.Context, bookID, text string, score int) (review.Review, error) {
	if f.panics {
		panic("boom")
	}
	return f.review, f.err
}
func (f *fakeReviews) Get(context.Context, uuid.UUID) (review.Review, error) { return f.review, f.err }
func (f *fakeReviews) Update(context.Context, uuid.UUID, string, string, int) (review.Review, error) {
	return f.review, f.err
}
func (f *fakeReviews) Delete(context.Context, uuid.UUID) error { return f.err }

type fakeSearch struct {
	result    openlibrary.SearchResult
	err       error
	gotQuery  string
	gotPage   int
	wasCalled bool
}

func (f *fakeSearch) Search(_ context.Context, query string, page int) (openlibrary.SearchResult, error) {
	f.gotQuery, f.gotPage, f.wasCalled = query, page, true
	return f.result, f.err
}

type fakeDB struct{ err error }

func (f *fakeDB) Ping(context.Context) error { return f.err }

var reviewID1 = uuid.MustParse("0193a1b2-7c4e-7d2a-9f1e-3b5c8d9e0a12")

func sampleReview(status review.Status) review.Review {
	created := time.Date(2026, 12, 5, 10, 15, 30, 0, time.UTC)
	return review.Review{
		ID: reviewID1, BookID: "OL262421W", Text: "Great stories", Score: 9, Status: status,
		Book: review.Book{
			Title:    "The Adventures of Sherlock Holmes",
			Authors:  []review.Author{{Name: "Arthur Conan Doyle", BirthDate: "1859"}},
			Subjects: []string{"Mystery"},
			CoverURL: "https://covers.openlibrary.org/b/id/1-M.jpg",
		},
		CreatedAt: created, UpdatedAt: created,
	}
}

type testServer struct {
	reviews *fakeReviews
	search  *fakeSearch
	db      *fakeDB
	broker  *fakeDB
	router  http.Handler
}

func newTestServer() *testServer {
	s := &testServer{reviews: &fakeReviews{}, search: &fakeSearch{}, db: &fakeDB{}, broker: &fakeDB{}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	s.router = NewRouter(s.reviews, s.search, s.db, s.broker, logger, 100)
	return s
}

func (s *testServer) do(method, target, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), "response is not JSON: %q", rec.Body.String())
	return body
}

func assertProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	require.Equal(t, status, rec.Code, "body %s", rec.Body.String())
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	body := decode(t, rec)
	assert.Equal(t, float64(status), body["status"])
	assert.Equal(t, "about:blank", body["type"])
	assert.NotEmpty(t, body["title"])
	assert.Equal(t, rec.Header().Get("X-Request-ID"), body["request_id"], "request_id must match the X-Request-ID header")
	return body
}

// fieldErrors returns the field names listed in the errors of a problem.
func fieldErrors(body map[string]any) []string {
	var fields []string
	errs, _ := body["errors"].([]any)
	for _, e := range errs {
		fields = append(fields, e.(map[string]any)["field"].(string))
	}
	return fields
}

func TestCreateReview(t *testing.T) {
	s := newTestServer()
	s.reviews.review = sampleReview(review.StatusProcessing)

	rec := s.do(http.MethodPost, "/review", `{"id": "OL262421W", "review": "Great stories", "score": 9}`)

	require.Equal(t, http.StatusAccepted, rec.Code, "body %s", rec.Body.String())
	assert.Equal(t, "/review/"+reviewID1.String(), rec.Header().Get("Location"))
	body := decode(t, rec)
	assert.Equal(t, reviewID1.String(), body["id"])
	assert.Equal(t, "processing", body["status"])
}

func TestCreateReviewRejectsUnreadableBodies(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"not JSON", `{"id": "OL1W",`, http.StatusBadRequest},
		{"empty body", ``, http.StatusBadRequest},
		{"score as a string", `{"id": "OL1W", "review": "x", "score": "9"}`, http.StatusBadRequest},
		{"decimal score", `{"id": "OL1W", "review": "x", "score": 6.5}`, http.StatusBadRequest},
		{"too large", `{"review": "` + strings.Repeat("a", 70_000) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer()
			assertProblem(t, s.do(http.MethodPost, "/review", tt.body), tt.status)
		})
	}
}

func TestWrongTypeNamesTheField(t *testing.T) {
	s := newTestServer()
	body := assertProblem(t, s.do(http.MethodPost, "/review", `{"id": "OL1W", "review": "x", "score": "9"}`), http.StatusBadRequest)
	assert.Equal(t, []string{"score"}, fieldErrors(body))
}

func TestValidationErrorsListEveryField(t *testing.T) {
	s := newTestServer()
	s.reviews.err = &review.ValidationError{Fields: []review.FieldError{
		{Field: "score", Message: "must be between 1 and 10"},
		{Field: "review", Message: "must not be empty"},
	}}

	body := assertProblem(t, s.do(http.MethodPost, "/review", `{"id": "OL1W", "review": "", "score": 0}`), http.StatusUnprocessableEntity)
	assert.Equal(t, []any{
		map[string]any{"field": "score", "message": "must be between 1 and 10"},
		map[string]any{"field": "review", "message": "must not be empty"},
	}, body["errors"])
}

func TestErrorsAreMappedToStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		status     int
		retryAfter string
	}{
		{"review not found", review.ErrNotFound, http.StatusNotFound, ""},
		{"open library circuit open", &openlibrary.UnavailableError{RetryAfter: 30 * time.Second}, http.StatusServiceUnavailable, "30"},
		{"open library rate limit, rounded up", &openlibrary.UnavailableError{RetryAfter: 1500 * time.Millisecond}, http.StatusServiceUnavailable, "2"},
		{"too many books waiting", service.ErrTooManyPendingBooks, http.StatusServiceUnavailable, "60"},
		{"open library timeout", openlibrary.ErrTimeout, http.StatusGatewayTimeout, ""},
		{"open library error", openlibrary.ErrUpstream, http.StatusBadGateway, ""},
		{"database down", storage.ErrUnavailable, http.StatusServiceUnavailable, ""},
		{"bug", errors.New("sql: Scan error on column index 3: secret detail"), http.StatusInternalServerError, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer()
			s.reviews.err = tt.err
			rec := s.do(http.MethodPost, "/review", `{"id": "OL1W", "review": "x", "score": 5}`)
			assertProblem(t, rec, tt.status)
			assert.Equal(t, tt.retryAfter, rec.Header().Get("Retry-After"))
			assert.NotContains(t, rec.Body.String(), "secret detail", "internal details must not leak")
		})
	}
}

func TestGetReviewAnswersAccordingToTheStatus(t *testing.T) {
	t.Run("processing", func(t *testing.T) {
		s := newTestServer()
		s.reviews.review = sampleReview(review.StatusProcessing)
		rec := s.do(http.MethodGet, "/review/"+reviewID1.String(), "")
		require.Equal(t, http.StatusAccepted, rec.Code)
		assert.NotEmpty(t, rec.Header().Get("Retry-After"))
		assert.Equal(t, map[string]any{"id": "OL262421W"}, decode(t, rec)["book"], "while processing the book has only its id")
	})

	t.Run("completed", func(t *testing.T) {
		s := newTestServer()
		s.reviews.review = sampleReview(review.StatusCompleted)
		rec := s.do(http.MethodGet, "/review/"+reviewID1.String(), "")
		require.Equal(t, http.StatusOK, rec.Code)
		body := decode(t, rec)
		assert.Equal(t, "completed", body["status"])
		assert.Equal(t, "Great stories", body["review"])
		assert.Equal(t, float64(9), body["score"])
		assert.Equal(t, "2026-12-05T10:15:30Z", body["created_at"])
		// No description: an empty one is left out.
		assert.Equal(t, map[string]any{
			"id":        "OL262421W",
			"title":     "The Adventures of Sherlock Holmes",
			"authors":   []any{map[string]any{"name": "Arthur Conan Doyle", "birth_date": "1859"}},
			"subjects":  []any{"Mystery"},
			"cover_url": "https://covers.openlibrary.org/b/id/1-M.jpg",
		}, body["book"])
	})

	t.Run("failed", func(t *testing.T) {
		s := newTestServer()
		failed := sampleReview(review.StatusFailed)
		failed.FailureReason = "book not found on Open Library"
		s.reviews.review = failed
		body := assertProblem(t, s.do(http.MethodGet, "/review/"+reviewID1.String(), ""), http.StatusUnprocessableEntity)
		assert.Equal(t, reviewID1.String(), body["id"])
		assert.Equal(t, failed.FailureReason, body["reason"])
	})

	t.Run("not a UUID", func(t *testing.T) {
		s := newTestServer()
		assertProblem(t, s.do(http.MethodGet, "/review/not-a-uuid", ""), http.StatusNotFound)
	})
}

func TestUpdateAndDelete(t *testing.T) {
	s := newTestServer()
	s.reviews.review = sampleReview(review.StatusProcessing)

	rec := s.do(http.MethodPut, "/review/"+reviewID1.String(), `{"review": "Better", "score": 10}`)
	require.Equal(t, http.StatusOK, rec.Code, "PUT: body %s", rec.Body.String())
	assert.Equal(t, "processing", decode(t, rec)["status"])

	rec = s.do(http.MethodDelete, "/review/"+reviewID1.String(), "")
	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String(), "DELETE answers with no body")

	assertProblem(t, s.do(http.MethodDelete, "/review/123", ""), http.StatusNotFound)
}

func TestSearchBooks(t *testing.T) {
	s := newTestServer()
	s.search.result = openlibrary.SearchResult{Total: 41, Books: []openlibrary.BookSummary{
		{ID: "OL262421W", Title: "The Adventures of Sherlock Holmes", Authors: []string{"Arthur Conan Doyle"}, FirstPublishYear: 1892},
		{ID: "OL2W", Title: "No authors"},
	}}

	rec := s.do(http.MethodGet, "/book/search?q=++sherlock+holmes+&page=2", "")
	require.Equal(t, http.StatusOK, rec.Code, "body %s", rec.Body.String())
	assert.Equal(t, "sherlock holmes", s.search.gotQuery)
	assert.Equal(t, 2, s.search.gotPage)
	body := decode(t, rec)
	// 41 results, page 2 of 3.
	assert.Equal(t, float64(41), body["count"])
	assert.Equal(t, float64(2), body["page"])
	assert.Equal(t, true, body["has_next"])
	results := body["results"].([]any)
	require.Len(t, results, 2)
	assert.Equal(t, []any{}, results[1].(map[string]any)["authors"], "a book without authors has an empty list")
}

func TestSearchLastAndEmptyPages(t *testing.T) {
	s := newTestServer()
	s.search.result = openlibrary.SearchResult{Total: 40, Books: []openlibrary.BookSummary{}}
	body := decode(t, s.do(http.MethodGet, "/book/search?q=x&page=2", ""))
	assert.Equal(t, false, body["has_next"], "page 2 of 2")
	assert.Equal(t, []any{}, body["results"], "an empty list, not null")
}

func TestSearchValidation(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{"missing q", "/book/search"},
		{"blank q", "/book/search?q=+++"},
		{"q too long", "/book/search?q=" + strings.Repeat("a", 201)},
		{"page zero", "/book/search?q=x&page=0"},
		{"page not a number", "/book/search?q=x&page=two"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer()
			assertProblem(t, s.do(http.MethodGet, tt.query, ""), http.StatusBadRequest)
			assert.False(t, s.search.wasCalled, "Open Library must not be called for an invalid search")
		})
	}
}

func TestPanicBecomesAGeneric500(t *testing.T) {
	s := newTestServer()
	s.reviews.panics = true
	body := assertProblem(t, s.do(http.MethodPost, "/review", `{"id": "OL1W", "review": "x", "score": 5}`), http.StatusInternalServerError)
	assert.Equal(t, "An unexpected error occurred.", body["detail"])

	s.reviews.panics = false
	s.reviews.review = sampleReview(review.StatusProcessing)
	rec := s.do(http.MethodPost, "/review", `{"id": "OL1W", "review": "x", "score": 5}`)
	assert.Equal(t, http.StatusAccepted, rec.Code, "after a panic the server must keep working")
}

func TestRequestID(t *testing.T) {
	s := newTestServer()
	got := s.do(http.MethodGet, "/healthz", "", "X-Request-ID", "client-id.42").Header().Get("X-Request-ID")
	assert.Equal(t, "client-id.42", got, "a valid client ID is kept")

	for _, unsafe := range []string{"evil\nlog line", strings.Repeat("a", 65), "a b"} {
		got := s.do(http.MethodGet, "/healthz", "", "X-Request-ID", unsafe).Header().Get("X-Request-ID")
		assert.NoError(t, uuid.Validate(got), "unsafe ID %q must be replaced by a generated UUID", unsafe)
	}

	got = s.do(http.MethodGet, "/healthz", "").Header().Get("X-Request-ID")
	assert.NoError(t, uuid.Validate(got), "a missing ID is replaced by a generated UUID")
}

func TestHealth(t *testing.T) {
	tests := []struct {
		name           string
		dbErr          error
		brokerErr      error
		code           int
		status         string
		database, amqp string
	}{
		{"all up", nil, nil, http.StatusOK, "ok", "ok", "ok"},
		// Reviews are still accepted and wait in the outbox, so the API stays in service.
		{"rabbitmq down", nil, errors.New("connection refused"), http.StatusOK, "degraded", "ok", "unavailable"},
		{"database down", storage.ErrUnavailable, nil, http.StatusServiceUnavailable, "unavailable", "unavailable", "ok"},
		{"both down", storage.ErrUnavailable, errors.New("connection refused"), http.StatusServiceUnavailable, "unavailable", "unavailable", "unavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestServer()
			s.db.err, s.broker.err = tt.dbErr, tt.brokerErr
			rec := s.do(http.MethodGet, "/healthz", "")
			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, map[string]any{
				"status": tt.status,
				"checks": map[string]any{"database": tt.database, "rabbitmq": tt.amqp},
			}, decode(t, rec))
		})
	}
}

func TestRequestsBeyondTheLimitAreRefusedAtOnce(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	router := gin.New()
	router.Use(limitRequests(1))
	router.GET("/slow", func(c *gin.Context) {
		close(started)
		<-release
		c.Status(http.StatusOK)
	})
	router.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	get := func(target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil))
		return rec
	}

	first := make(chan int)
	go func() { first <- get("/slow").Code }()
	<-started

	busy := get("/slow")
	assert.Equal(t, http.StatusServiceUnavailable, busy.Code, "second request while the first is in progress")
	assert.Equal(t, "1", busy.Header().Get("Retry-After"))
	assert.Equal(t, http.StatusOK, get("/healthz").Code, "the health check is never refused")

	close(release)
	assert.Equal(t, http.StatusOK, <-first)
	assert.Equal(t, http.StatusOK, get("/healthz").Code)
}

func TestUnknownRoute(t *testing.T) {
	s := newTestServer()
	assertProblem(t, s.do(http.MethodGet, "/reviews", ""), http.StatusNotFound)
}
