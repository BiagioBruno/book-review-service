package openlibrary

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		RequestsPerSecond:  math.Inf(1), // no rate limit, unless a test sets one
		MaxConcurrentCalls: 10,
		BreakerFailures:    5,
		BreakerOpenTime:    30 * time.Second,
	}
}

func TestSearch(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/search.json", r.URL.Path)
		q := r.URL.Query()
		assert.Equal(t, "sherlock holmes", q.Get("q"))
		assert.Equal(t, "2", q.Get("page"))
		assert.Equal(t, "20", q.Get("limit"))
		assert.Equal(t, "book-review-test (test@example.org)", r.Header.Get("User-Agent"))
		w.Write([]byte(`{"numFound": 8692, "docs": [
			{"key": "/works/OL262421W", "title": "The Adventures of Sherlock Holmes",
			 "author_name": ["Arthur Conan Doyle"], "cover_i": 6717853, "first_publish_year": 1892},
			{"key": "/books/OL7353617M", "title": "An edition, not a work"},
			{"key": "/works/OL262463W", "title": "Memoirs of Sherlock Holmes"}
		]}`))
	})

	result, err := client.Search(context.Background(), "sherlock holmes", 2)
	require.NoError(t, err)
	assert.Equal(t, 8692, result.Total)
	assert.Equal(t, []BookSummary{
		{
			ID: "OL262421W", Title: "The Adventures of Sherlock Holmes", Authors: []string{"Arthur Conan Doyle"},
			FirstPublishYear: 1892, CoverURL: "https://covers.openlibrary.org/b/id/6717853-M.jpg",
		},
		{ID: "OL262463W", Title: "Memoirs of Sherlock Holmes"},
	}, result.Books, "editions are skipped")
}

func TestSearchPagePastTheEnd(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"numFound": 3, "docs": []}`))
	})
	result, err := client.Search(context.Background(), "rare", 99)
	require.NoError(t, err)
	assert.Equal(t, SearchResult{Total: 3, Books: []BookSummary{}}, result, "an empty list, not nil")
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
				assert.Equal(t, "/works/OL1W.json", r.URL.Path)
				if tt.status == http.StatusMovedPermanently {
					w.Header().Set("Location", "/books/OL1M.json")
				}
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			})
			got, err := client.WorkExists(context.Background(), "OL1W")
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    error
	}{
		{
			name:    "server error",
			handler: func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadGateway) },
			want:    ErrUpstream,
		},
		{
			name:    "unreadable response",
			handler: func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>maintenance</html>")) },
			want:    ErrUpstream,
		},
		{
			name: "too slow",
			handler: func(w http.ResponseWriter, r *http.Request) {
				select {
				case <-r.Context().Done():
				case <-time.After(time.Second):
				}
			},
			want: ErrTimeout,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := newTestClient(t, tt.handler)
			_, err := client.WorkExists(context.Background(), "OL1W")
			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestRateLimitedByOpenLibrary(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	_, err := client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	require.ErrorAs(t, err, &unavailable)
	assert.Equal(t, 7*time.Second, unavailable.RetryAfter)
	assert.True(t, unavailable.IsBusy(), "Open Library works, it only asks to slow down")
}

func TestCircuitBreakerOpensAfterConsecutiveFailures(t *testing.T) {
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	for range 5 {
		_, err := client.WorkExists(context.Background(), "OL1W")
		require.ErrorIs(t, err, ErrUpstream, "before the circuit opens")
	}

	_, err := client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	require.ErrorAs(t, err, &unavailable)
	assert.Equal(t, 30*time.Second, unavailable.RetryAfter)
	assert.False(t, unavailable.IsBusy(), "an open circuit means Open Library is failing")
	assert.Equal(t, int32(5), calls.Load(), "an open circuit must not call Open Library")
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
	assert.Equal(t, int32(12), calls.Load(), "404 and 429 must not open the circuit")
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

	exists, err := client.WorkExists(context.Background(), "OL1W")
	require.NoError(t, err, "trial call")
	assert.True(t, exists)
	_, err = client.WorkExists(context.Background(), "OL1W")
	assert.NoError(t, err, "the circuit must be closed again")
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
		go client.Search(context.Background(), "dune", 1)
	}
	<-started
	<-started

	_, err := client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	require.ErrorAs(t, err, &unavailable, "third concurrent call")
	assert.True(t, unavailable.IsBusy())
}

func TestSearchWaitsForItsTurn(t *testing.T) {
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"numFound": 0, "docs": []}`))
	})
	client.limiter.SetLimit(20) // one call every 50 ms, with a 200 ms timeout

	for i := range 2 {
		_, err := client.Search(context.Background(), "dune", 1)
		require.NoError(t, err, "search %d", i+1)
	}
	assert.Equal(t, int32(2), calls.Load(), "Open Library calls")
}

func TestSearchGivesUpWhenItsTurnComesAfterHalfTheTimeout(t *testing.T) {
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"numFound": 0, "docs": []}`))
	})
	client.limiter.SetLimit(0.5) // one call every two seconds, with a 200 ms timeout

	_, err := client.Search(context.Background(), "dune", 1)
	require.NoError(t, err, "first search")
	start := time.Now()
	_, err = client.Search(context.Background(), "dune", 1)
	var unavailable *UnavailableError
	require.ErrorAs(t, err, &unavailable, "second search")
	assert.True(t, unavailable.IsBusy())
	assert.Less(t, time.Since(start), 100*time.Millisecond, "it does not wait for nothing")
	assert.Equal(t, int32(1), calls.Load(), "Open Library calls")
}

func TestWorkExistsDoesNotWaitForATurn(t *testing.T) {
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"type": {"key": "/type/work"}}`))
	})
	client.limiter.SetLimit(10) // a search would wait 100 ms for the next call

	_, err := client.WorkExists(context.Background(), "OL1W")
	require.NoError(t, err, "first check")
	_, err = client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	require.ErrorAs(t, err, &unavailable, "second check, right after")
	assert.True(t, unavailable.IsBusy())
	assert.Equal(t, int32(1), calls.Load(), "Open Library calls")
}

func TestCancelledRequestDoesNotOpenTheCircuit(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	for range 6 {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		_, err := client.WorkExists(ctx, "OL1W")
		cancel()
		require.ErrorIs(t, err, context.DeadlineExceeded, "the caller's context error")
	}
	assert.Equal(t, "closed", client.breaker.State().String())
}

func TestTimeoutsOpenTheCircuit(t *testing.T) {
	client, calls := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	})
	for range 5 {
		_, err := client.WorkExists(context.Background(), "OL1W")
		require.ErrorIs(t, err, ErrTimeout)
	}
	_, err := client.WorkExists(context.Background(), "OL1W")
	var unavailable *UnavailableError
	assert.ErrorAs(t, err, &unavailable, "after 5 timeouts the circuit is open")
	assert.Equal(t, int32(5), calls.Load(), "Open Library calls")
}
