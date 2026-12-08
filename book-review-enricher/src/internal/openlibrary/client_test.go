package openlibrary

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"book-review-enricher/internal/enrichment"
)

const sherlockWork = `{
	"type": {"key": "/type/work"},
	"title": "The Adventures of Sherlock Holmes",
	"subjects": ["a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"],
	"description": {"type": "/type/text", "value": "Twelve stories."},
	"covers": [-1, 6717853, 10203203],
	"authors": [
		{"author": {"key": "/authors/OL161167A"}, "type": {"key": "/type/author_role"}},
		{"author": {"key": "/authors/OL404A"}}
	]
}`

const doyle = `{"name": "Arthur Conan Doyle", "birth_date": "1859-05-22", "death_date": "1930-07-07"}`

// fakeOpenLibrary answers each path with the given status and body; unknown paths get 404.
type fakeOpenLibrary struct {
	mu     sync.Mutex
	routes map[string]route
	calls  map[string]int
	delay  time.Duration
}

type route struct {
	status int
	body   string
}

func newFakeOpenLibrary(t *testing.T, routes map[string]route) (*fakeOpenLibrary, *Client) {
	f := &fakeOpenLibrary{routes: routes, calls: map[string]int{}}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	return f, NewClient(Config{
		BaseURL:           server.URL,
		UserAgent:         "book-review-service (test)",
		Timeout:           200 * time.Millisecond,
		RequestsPerSecond: 1000,
		BreakerFailures:   3,
		BreakerOpenTime:   time.Minute,
	})
}

func (f *fakeOpenLibrary) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.calls[r.URL.Path]++
	rt, ok := f.routes[r.URL.Path]
	delay := f.delay
	f.mu.Unlock()
	time.Sleep(delay)
	if r.Header.Get("User-Agent") != "book-review-service (test)" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if !ok {
		rt = route{http.StatusNotFound, `{"error": "notfound"}`}
	}
	if rt.status == http.StatusMovedPermanently {
		w.Header().Set("Location", "/books/OL7353617M.json")
	}
	if rt.status == http.StatusTooManyRequests {
		w.Header().Set("Retry-After", "7")
	}
	w.WriteHeader(rt.status)
	fmt.Fprint(w, rt.body)
}

func (f *fakeOpenLibrary) callsTo(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[path]
}

func TestFetchBook(t *testing.T) {
	_, client := newFakeOpenLibrary(t, map[string]route{
		"/works/OL262421W.json":   {200, sherlockWork},
		"/authors/OL161167A.json": {200, doyle},
		// OL404A is missing: that author is skipped.
	})

	book, err := client.FetchBook(context.Background(), "OL262421W")
	require.NoError(t, err)
	// The first valid cover ID, the first 10 subjects, the authors that were found.
	assert.Equal(t, enrichment.Book{
		Title:       "The Adventures of Sherlock Holmes",
		Authors:     []enrichment.Author{{Name: "Arthur Conan Doyle", BirthDate: "1859-05-22", DeathDate: "1930-07-07"}},
		Subjects:    []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j"},
		Description: "Twelve stories.",
		CoverURL:    "https://covers.openlibrary.org/b/id/6717853-M.jpg",
	}, book)
}

func TestFetchBookWithLittleData(t *testing.T) {
	_, client := newFakeOpenLibrary(t, map[string]route{
		"/works/OL1W.json": {200, `{"type": {"key": "/type/work"}, "title": "T", "description": "Plain text."}`},
	})
	book, err := client.FetchBook(context.Background(), "OL1W")
	require.NoError(t, err)
	// Empty lists, not nil: they are stored as JSON.
	assert.Equal(t, enrichment.Book{
		Title:       "T",
		Authors:     []enrichment.Author{},
		Subjects:    []string{},
		Description: "Plain text.",
	}, book)
}

func TestFetchBookErrors(t *testing.T) {
	tests := []struct {
		name   string
		routes map[string]route
		want   error
	}{
		{"unknown work", nil, enrichment.ErrBookNotFound},
		{"edition ID redirected", map[string]route{"/works/OL1W.json": {301, ""}}, enrichment.ErrBookNotFound},
		{"merged work", map[string]route{"/works/OL1W.json": {200, `{"type": {"key": "/type/redirect"}}`}}, enrichment.ErrBookNotFound},
		{"server error", map[string]route{"/works/OL1W.json": {503, ""}}, ErrUpstream},
		{"unreadable work", map[string]route{"/works/OL1W.json": {200, `<html>`}}, ErrUpstream},
		{"author server error", map[string]route{
			"/works/OL1W.json":   {200, `{"type": {"key": "/type/work"}, "authors": [{"author": {"key": "/authors/OL1A"}}]}`},
			"/authors/OL1A.json": {500, ""},
		}, ErrUpstream},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, client := newFakeOpenLibrary(t, tt.routes)
			_, err := client.FetchBook(context.Background(), "OL1W")
			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestTooManyRequestsIsTemporary(t *testing.T) {
	_, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {429, ""}})
	_, err := client.FetchBook(context.Background(), "OL1W")
	var unavailable *UnavailableError
	require.ErrorAs(t, err, &unavailable)
	assert.Equal(t, 7*time.Second, unavailable.RetryAfter)
}

func TestSlowAnswerIsATimeout(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {200, `{}`}})
	f.delay = time.Second
	_, err := client.FetchBook(context.Background(), "OL1W")
	assert.ErrorIs(t, err, ErrTimeout)
}

func TestBreakerOpensAfterFailuresAndStopsCalling(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {500, ""}})
	for range 3 {
		client.FetchBook(context.Background(), "OL1W")
	}
	_, err := client.FetchBook(context.Background(), "OL1W")
	var unavailable *UnavailableError
	require.ErrorAs(t, err, &unavailable, "once the circuit is open")
	assert.Equal(t, 3, f.callsTo("/works/OL1W.json"), "an open circuit makes no call")
}

func TestMissingBooksAndRateLimitsDoNotOpenTheBreaker(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{
		"/works/OL2W.json": {429, ""},
		"/works/OL3W.json": {200, `{"type": {"key": "/type/work"}, "title": "T"}`},
	})
	for range 5 {
		client.FetchBook(context.Background(), "OL1W") // 404
		client.FetchBook(context.Background(), "OL2W") // 429
	}
	_, err := client.FetchBook(context.Background(), "OL3W")
	assert.NoError(t, err, "the circuit must still be closed")
	assert.Equal(t, 5, f.callsTo("/works/OL1W.json"), "every 404 must reach Open Library")
}

func TestShutdownDoesNotOpenTheBreaker(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {200, `{"type": {"key": "/type/work"}}`}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for range 5 {
		_, err := client.FetchBook(ctx, "OL1W")
		require.ErrorIs(t, err, context.Canceled)
	}
	_, err := client.FetchBook(context.Background(), "OL1W")
	assert.NoError(t, err, "stopped calls must not open the circuit")
	assert.Equal(t, 1, f.callsTo("/works/OL1W.json"), "cancelled calls must not reach Open Library")
}

func TestConcurrentFetchesOfTheSameBookShareOneCall(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {200, `{"type": {"key": "/type/work"}, "title": "T"}`}})
	f.delay = 100 * time.Millisecond

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			book, err := client.FetchBook(context.Background(), "OL1W")
			assert.NoError(t, err)
			assert.Equal(t, "T", book.Title)
		})
	}
	wg.Wait()
	assert.Equal(t, 1, f.callsTo("/works/OL1W.json"), "calls for 10 concurrent fetches")
}

func TestRateLimiterSpacesCalls(t *testing.T) {
	_, client := newFakeOpenLibrary(t, nil)
	client.limiter.SetLimit(10) // one call every 100 ms
	start := time.Now()
	for i := range 4 {
		client.FetchBook(context.Background(), fmt.Sprintf("OL%dW", i))
	}
	// 300 ms in theory; a little less is allowed for the timer's precision.
	assert.GreaterOrEqual(t, time.Since(start), 250*time.Millisecond, "4 calls")
}
