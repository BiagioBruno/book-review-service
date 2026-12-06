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

	"book-review-api/internal/openlibrary"
	"book-review-api/internal/review"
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
	s.router = NewRouter(s.reviews, s.search, s.db, s.broker, logger)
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
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %q", rec.Body.String())
	}
	return body
}

func assertProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) map[string]any {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, status, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}
	body := decode(t, rec)
	if body["status"] != float64(status) || body["type"] != "about:blank" || body["title"] == "" {
		t.Errorf("not a valid problem: %v", body)
	}
	if body["request_id"] != rec.Header().Get("X-Request-ID") {
		t.Errorf("request_id %v does not match the X-Request-ID header %q", body["request_id"], rec.Header().Get("X-Request-ID"))
	}
	return body
}

func TestCreateReview(t *testing.T) {
	s := newTestServer()
	s.reviews.review = sampleReview(review.StatusProcessing)

	rec := s.do(http.MethodPost, "/review", `{"id": "OL262421W", "review": "Great stories", "score": 9}`)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202 (body %s)", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/review/"+reviewID1.String() {
		t.Errorf("Location = %q", loc)
	}
	body := decode(t, rec)
	if body["id"] != reviewID1.String() || body["status"] != "processing" {
		t.Errorf("body = %v", body)
	}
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
	errs, _ := body["errors"].([]any)
	if len(errs) != 1 || errs[0].(map[string]any)["field"] != "score" {
		t.Errorf("errors = %v, want one entry for score", body["errors"])
	}
}

func TestValidationErrorsListEveryField(t *testing.T) {
	s := newTestServer()
	s.reviews.err = &review.ValidationError{Fields: []review.FieldError{
		{Field: "score", Message: "must be between 1 and 10"},
		{Field: "review", Message: "must not be empty"},
	}}

	body := assertProblem(t, s.do(http.MethodPost, "/review", `{"id": "OL1W", "review": "", "score": 0}`), http.StatusUnprocessableEntity)
	errs, _ := body["errors"].([]any)
	if len(errs) != 2 {
		t.Fatalf("errors = %v, want 2 entries", body["errors"])
	}
	first := errs[0].(map[string]any)
	if first["field"] != "score" || first["message"] != "must be between 1 and 10" {
		t.Errorf("first error = %v", first)
	}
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
			body := assertProblem(t, rec, tt.status)
			if got := rec.Header().Get("Retry-After"); got != tt.retryAfter {
				t.Errorf("Retry-After = %q, want %q", got, tt.retryAfter)
			}
			if strings.Contains(rec.Body.String(), "secret detail") {
				t.Errorf("internal details leaked: %v", body)
			}
		})
	}
}

func TestGetReviewAnswersAccordingToTheStatus(t *testing.T) {
	t.Run("processing", func(t *testing.T) {
		s := newTestServer()
		s.reviews.review = sampleReview(review.StatusProcessing)
		rec := s.do(http.MethodGet, "/review/"+reviewID1.String(), "")
		if rec.Code != http.StatusAccepted || rec.Header().Get("Retry-After") == "" {
			t.Fatalf("status = %d, Retry-After = %q; want 202 with Retry-After", rec.Code, rec.Header().Get("Retry-After"))
		}
		book := decode(t, rec)["book"].(map[string]any)
		if len(book) != 1 || book["id"] != "OL262421W" {
			t.Errorf("while processing the book must only have its id, got %v", book)
		}
	})

	t.Run("completed", func(t *testing.T) {
		s := newTestServer()
		s.reviews.review = sampleReview(review.StatusCompleted)
		rec := s.do(http.MethodGet, "/review/"+reviewID1.String(), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := decode(t, rec)
		book := body["book"].(map[string]any)
		if body["status"] != "completed" || body["review"] != "Great stories" || body["score"] != float64(9) ||
			body["created_at"] != "2026-12-05T10:15:30Z" {
			t.Errorf("body = %v", body)
		}
		author := book["authors"].([]any)[0].(map[string]any)
		if book["title"] != "The Adventures of Sherlock Holmes" || author["name"] != "Arthur Conan Doyle" ||
			book["cover_url"] == nil || book["subjects"] == nil {
			t.Errorf("book = %v", book)
		}
		if _, present := book["description"]; present {
			t.Error("an empty description should be left out")
		}
	})

	t.Run("failed", func(t *testing.T) {
		s := newTestServer()
		failed := sampleReview(review.StatusFailed)
		failed.FailureReason = "book no longer available on Open Library"
		s.reviews.review = failed
		body := assertProblem(t, s.do(http.MethodGet, "/review/"+reviewID1.String(), ""), http.StatusUnprocessableEntity)
		if body["id"] != reviewID1.String() || body["reason"] != failed.FailureReason {
			t.Errorf("body = %v", body)
		}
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
	if rec.Code != http.StatusOK || decode(t, rec)["status"] != "processing" {
		t.Errorf("PUT: status %d, body %s", rec.Code, rec.Body.String())
	}

	rec = s.do(http.MethodDelete, "/review/"+reviewID1.String(), "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("DELETE: status %d, body %q; want 204 and no body", rec.Code, rec.Body.String())
	}

	assertProblem(t, s.do(http.MethodDelete, "/review/123", ""), http.StatusNotFound)
}

func TestSearchBooks(t *testing.T) {
	s := newTestServer()
	s.search.result = openlibrary.SearchResult{Total: 41, Books: []openlibrary.BookSummary{
		{ID: "OL262421W", Title: "The Adventures of Sherlock Holmes", Authors: []string{"Arthur Conan Doyle"}, FirstPublishYear: 1892},
		{ID: "OL2W", Title: "No authors"},
	}}

	rec := s.do(http.MethodGet, "/book/search?q=++sherlock+holmes+&page=2", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (body %s)", rec.Code, rec.Body.String())
	}
	if s.search.gotQuery != "sherlock holmes" || s.search.gotPage != 2 {
		t.Errorf("searched %q page %d", s.search.gotQuery, s.search.gotPage)
	}
	body := decode(t, rec)
	if body["count"] != float64(41) || body["page"] != float64(2) || body["has_next"] != true {
		t.Errorf("41 results, page 2 of 3: body = %v", body)
	}
	results := body["results"].([]any)
	if len(results) != 2 || results[1].(map[string]any)["authors"] == nil {
		t.Errorf("results = %v; a book without authors must have an empty list", results)
	}
}

func TestSearchLastAndEmptyPages(t *testing.T) {
	s := newTestServer()
	s.search.result = openlibrary.SearchResult{Total: 40, Books: []openlibrary.BookSummary{}}
	body := decode(t, s.do(http.MethodGet, "/book/search?q=x&page=2", ""))
	if body["has_next"] != false {
		t.Errorf("page 2 of 2: has_next = %v", body["has_next"])
	}
	if results, ok := body["results"].([]any); !ok || len(results) != 0 {
		t.Errorf("results = %v, want an empty list", body["results"])
	}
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
			if s.search.wasCalled {
				t.Error("Open Library was called for an invalid search")
			}
		})
	}
}

func TestPanicBecomesAGeneric500(t *testing.T) {
	s := newTestServer()
	s.reviews.panics = true
	body := assertProblem(t, s.do(http.MethodPost, "/review", `{"id": "OL1W", "review": "x", "score": 5}`), http.StatusInternalServerError)
	if body["detail"] != "An unexpected error occurred." {
		t.Errorf("detail = %v", body["detail"])
	}

	s.reviews.panics = false
	s.reviews.review = sampleReview(review.StatusProcessing)
	if rec := s.do(http.MethodPost, "/review", `{"id": "OL1W", "review": "x", "score": 5}`); rec.Code != http.StatusAccepted {
		t.Errorf("after a panic the server must keep working, got %d", rec.Code)
	}
}

func TestRequestID(t *testing.T) {
	s := newTestServer()
	if got := s.do(http.MethodGet, "/healthz", "", "X-Request-ID", "client-id.42").Header().Get("X-Request-ID"); got != "client-id.42" {
		t.Errorf("a valid client ID must be kept, got %q", got)
	}
	for _, unsafe := range []string{"evil\nlog line", strings.Repeat("a", 65), "a b"} {
		got := s.do(http.MethodGet, "/healthz", "", "X-Request-ID", unsafe).Header().Get("X-Request-ID")
		if got == unsafe || uuid.Validate(got) != nil {
			t.Errorf("unsafe ID %q: got %q, want a generated UUID", unsafe, got)
		}
	}
	if got := s.do(http.MethodGet, "/healthz", "").Header().Get("X-Request-ID"); uuid.Validate(got) != nil {
		t.Errorf("missing ID: got %q, want a generated UUID", got)
	}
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
			body := decode(t, rec)
			checks := body["checks"].(map[string]any)
			if rec.Code != tt.code || body["status"] != tt.status || checks["database"] != tt.database || checks["rabbitmq"] != tt.amqp {
				t.Errorf("got %d %v", rec.Code, body)
			}
		})
	}
}

func TestUnknownRoute(t *testing.T) {
	s := newTestServer()
	assertProblem(t, s.do(http.MethodGet, "/reviews", ""), http.StatusNotFound)
}
