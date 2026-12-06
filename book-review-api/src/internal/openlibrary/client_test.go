package openlibrary

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) (*Client, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	return NewClient(testConfig(server.URL)), &calls
}

func testConfig(baseURL string) Config {
	return Config{
		BaseURL:            baseURL,
		UserAgent:          "book-review-test (test@example.org)",
		Timeout:            200 * time.Millisecond,
		RequestsPerSecond:  1000,
		MaxConcurrentCalls: 10,
		BreakerFailures:    5,
		BreakerOpenTime:    30 * time.Second,
	}
}

func TestSearch(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("q") != "sherlock holmes" || q.Get("page") != "2" || q.Get("limit") != "20" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		if got := r.Header.Get("User-Agent"); got != "book-review-test (test@example.org)" {
			t.Errorf("User-Agent = %q", got)
		}
		w.Write([]byte(`{"numFound": 8692, "docs": [
			{"key": "/works/OL262421W", "title": "The Adventures of Sherlock Holmes",
			 "author_name": ["Arthur Conan Doyle"], "cover_i": 6717853, "first_publish_year": 1892},
			{"key": "/books/OL7353617M", "title": "An edition, not a work"},
			{"key": "/works/OL262463W", "title": "Memoirs of Sherlock Holmes"}
		]}`))
	})

	result, err := client.Search(context.Background(), "sherlock holmes", 2)
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}
	if result.Total != 8692 {
		t.Errorf("Total = %d, want 8692", result.Total)
	}
	if len(result.Books) != 2 {
		t.Fatalf("got %d books, want 2 (editions are skipped)", len(result.Books))
	}
	first := result.Books[0]
	if first.ID != "OL262421W" || first.Authors[0] != "Arthur Conan Doyle" || first.FirstPublishYear != 1892 {
		t.Errorf("unexpected first book: %+v", first)
	}
	if first.CoverURL != "https://covers.openlibrary.org/b/id/6717853-M.jpg" {
		t.Errorf("CoverURL = %q", first.CoverURL)
	}
	if result.Books[1].CoverURL != "" {
		t.Errorf("a book without cover got CoverURL %q", result.Books[1].CoverURL)
	}
}

func TestSearchPagePastTheEnd(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"numFound": 3, "docs": []}`))
	})
	result, err := client.Search(context.Background(), "rare", 99)
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}
	if result.Total != 3 || result.Books == nil || len(result.Books) != 0 {
		t.Errorf("got %+v, want total 3 and an empty, non-nil list", result)
	}
}

func TestWorkExists(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   bool
	}{
		{"work", http.StatusOK, `{"key": "/works/OL1W", "type": {"key": "/type/work"}}`, true},
		{"unknown", http.StatusNotFound, `{"error": "notfound"}`, false},
		{"merged into another work", http.StatusOK, `{"type": {"key": "/type/redirect"}, "location": "/works/OL2W"}`, false},
		{"deleted", http.StatusOK, `{"type": {"key": "/type/delete"}}`, false},
		{"redirect", http.StatusMovedPermanently, ``, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/works/OL1W.json" {
					t.Errorf("path = %s", r.URL.Path)
				}
				if tt.status == http.StatusMovedPermanently {
					w.Header().Set("Location", "/books/OL1M.json")
				}
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			})
			got, err := client.WorkExists(context.Background(), "OL1W")
			if err != nil {
				t.Fatalf("WorkExists() error: %v", err)
			}
			if got != tt.want {
				t.Errorf("WorkExists() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		check   func(error) bool
	}{
		{
			name:    "server error",
			handler: func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadGateway) },
			check:   func(err error) bool { return errors.Is(err, ErrUpstream) },
		},
		{
			name:    "unreadable response",
			handler: func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>maintenance</html>")) },
			check:   func(err error) bool { return errors.Is(err, ErrUpstream) },
		},
		{
			name: "too slow",
			handler: func(w http.ResponseWriter, r *http.Request) {
				select {
				case <-r.Context().Done():
				case <-time.After(time.Second):
				}
			},
			check: func(err error) bool { return errors.Is(err, ErrTimeout) },
		},
		{
			name: "rate limited by Open Library",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Retry-After", "7")
				w.WriteHeader(http.StatusTooManyRequests)
			},
			check: func(err error) bool {
				var unavailable *UnavailableError
				return errors.As(err, &unavailable) && unavailable.RetryAfter == 7*time.Second
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newTestClient(t, tt.handler)
			_, err := client.WorkExists(context.Background(), "OL1W")
			if !tt.check(err) {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestCircuitBreakerOpensAfterConsecutiveFailures(t *testing.T) {
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	for range 5 {
		if _, err := client.WorkExists(context.Background(), "OL1W"); !errors.Is(err, ErrUpstream) {
			t.Fatalf("want ErrUpstream before the circuit opens, got %v", err)
		}
	}

	_, err := client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	if !errors.As(err, &unavailable) || unavailable.RetryAfter != 30*time.Second {
		t.Fatalf("want UnavailableError with the open time, got %v", err)
	}
	if calls.Load() != 5 {
		t.Errorf("Open Library was called %d times, want 5: an open circuit must not call it", calls.Load())
	}
}

func TestCircuitBreakerIgnoresNotFoundAndRateLimits(t *testing.T) {
	var status atomic.Int32
	status.Store(http.StatusNotFound)
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(int(status.Load()))
	})
	for range 6 {
		client.WorkExists(context.Background(), "OL1W")
	}
	status.Store(http.StatusTooManyRequests)
	for range 6 {
		client.WorkExists(context.Background(), "OL1W")
	}
	if calls.Load() != 12 {
		t.Errorf("Open Library was called %d times, want 12: 404 and 429 must not open the circuit", calls.Load())
	}
}

func TestCircuitBreakerClosesAfterSuccessfulTrial(t *testing.T) {
	var failing atomic.Bool
	failing.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failing.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte(`{"type": {"key": "/type/work"}}`))
	}))
	t.Cleanup(server.Close)
	cfg := testConfig(server.URL)
	cfg.BreakerOpenTime = 50 * time.Millisecond
	client := NewClient(cfg)

	for range 5 {
		client.WorkExists(context.Background(), "OL1W")
	}
	failing.Store(false)
	time.Sleep(60 * time.Millisecond)

	if exists, err := client.WorkExists(context.Background(), "OL1W"); err != nil || !exists {
		t.Fatalf("trial call: exists=%v err=%v, want true and no error", exists, err)
	}
	if _, err := client.WorkExists(context.Background(), "OL1W"); err != nil {
		t.Errorf("circuit should be closed again, got %v", err)
	}
}

func TestBulkheadRejectsCallsBeyondTheLimit(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{}, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		w.Write([]byte(`{"type": {"key": "/type/work"}}`))
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })
	cfg := testConfig(server.URL)
	cfg.MaxConcurrentCalls = 2
	cfg.Timeout = 5 * time.Second
	client := NewClient(cfg)

	for range 2 {
		go client.WorkExists(context.Background(), "OL1W")
	}
	<-started
	<-started

	_, err := client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("third concurrent call: want UnavailableError, got %v", err)
	}
}

func TestRateLimiterGivesUpWhenTheWaitExceedsTheTimeout(t *testing.T) {
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"type": {"key": "/type/work"}}`))
	})
	client.limiter.SetLimit(0.5) // one call every two seconds, with a 200 ms timeout

	if _, err := client.WorkExists(context.Background(), "OL1W"); err != nil {
		t.Fatalf("first call: %v", err)
	}
	_, err := client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	if !errors.As(err, &unavailable) {
		t.Fatalf("second call: want UnavailableError, got %v", err)
	}
	if calls.Load() != 1 {
		t.Errorf("Open Library was called %d times, want 1", calls.Load())
	}
}

func TestCancelledRequestDoesNotOpenTheCircuit(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	for range 6 {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		_, err := client.WorkExists(ctx, "OL1W")
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("want the caller's context error, got %v", err)
		}
	}
	if state := client.breaker.State().String(); state != "closed" {
		t.Errorf("circuit is %s, want closed", state)
	}
}

func TestTimeoutsOpenTheCircuit(t *testing.T) {
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	for range 5 {
		if _, err := client.WorkExists(context.Background(), "OL1W"); !errors.Is(err, ErrTimeout) {
			t.Fatalf("want ErrTimeout, got %v", err)
		}
	}
	_, err := client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	if !errors.As(err, &unavailable) || calls.Load() != 5 {
		t.Errorf("after 5 timeouts: err=%v, calls=%d; want an open circuit and 5 calls", err, calls.Load())
	}
}
