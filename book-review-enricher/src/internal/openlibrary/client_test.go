package openlibrary

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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
	if err != nil {
		t.Fatal(err)
	}
	if book.Title != "The Adventures of Sherlock Holmes" || book.Description != "Twelve stories." {
		t.Errorf("title %q, description %q", book.Title, book.Description)
	}
	if book.CoverURL != "https://covers.openlibrary.org/b/id/6717853-M.jpg" {
		t.Errorf("cover %q: the first valid cover ID must be used", book.CoverURL)
	}
	if len(book.Subjects) != 10 || book.Subjects[0] != "a" {
		t.Errorf("subjects %v, want the first 10", book.Subjects)
	}
	want := enrichment.Author{Name: "Arthur Conan Doyle", BirthDate: "1859-05-22", DeathDate: "1930-07-07"}
	if len(book.Authors) != 1 || book.Authors[0] != want {
		t.Errorf("authors %+v, want only %+v", book.Authors, want)
	}
}

func TestFetchBookWithLittleData(t *testing.T) {
	_, client := newFakeOpenLibrary(t, map[string]route{
		"/works/OL1W.json": {200, `{"type": {"key": "/type/work"}, "title": "T", "description": "Plain text."}`},
	})
	book, err := client.FetchBook(context.Background(), "OL1W")
	if err != nil {
		t.Fatal(err)
	}
	// Empty lists, not null: they are stored as JSON.
	if book.Description != "Plain text." || book.CoverURL != "" || book.Authors == nil || book.Subjects == nil {
		t.Errorf("unexpected book %+v", book)
	}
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
			if _, err := client.FetchBook(context.Background(), "OL1W"); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestTooManyRequestsIsTemporary(t *testing.T) {
	_, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {429, ""}})
	var unavailable *UnavailableError
	if _, err := client.FetchBook(context.Background(), "OL1W"); !errors.As(err, &unavailable) || unavailable.RetryAfter != 7*time.Second {
		t.Errorf("err = %v, want UnavailableError with Retry-After 7s", err)
	}
}

func TestSlowAnswerIsATimeout(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {200, `{}`}})
	f.delay = time.Second
	if _, err := client.FetchBook(context.Background(), "OL1W"); !errors.Is(err, ErrTimeout) {
		t.Errorf("err = %v, want ErrTimeout", err)
	}
}

func TestBreakerOpensAfterFailuresAndStopsCalling(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {500, ""}})
	for range 3 {
		client.FetchBook(context.Background(), "OL1W")
	}
	var unavailable *UnavailableError
	if _, err := client.FetchBook(context.Background(), "OL1W"); !errors.As(err, &unavailable) {
		t.Fatalf("err = %v, want UnavailableError once the circuit is open", err)
	}
	if n := f.callsTo("/works/OL1W.json"); n != 3 {
		t.Errorf("%d calls, want 3: an open circuit makes no call", n)
	}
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
	if _, err := client.FetchBook(context.Background(), "OL3W"); err != nil {
		t.Errorf("err = %v: the circuit must still be closed", err)
	}
	if f.callsTo("/works/OL1W.json") != 5 {
		t.Errorf("every 404 must reach Open Library")
	}
}

func TestShutdownDoesNotOpenTheBreaker(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {200, `{"type": {"key": "/type/work"}}`}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for range 5 {
		if _, err := client.FetchBook(ctx, "OL1W"); !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	}
	if _, err := client.FetchBook(context.Background(), "OL1W"); err != nil {
		t.Errorf("err = %v: stopped calls must not open the circuit", err)
	}
	if f.callsTo("/works/OL1W.json") != 1 {
		t.Errorf("cancelled calls must not reach Open Library")
	}
}

func TestConcurrentFetchesOfTheSameBookShareOneCall(t *testing.T) {
	f, client := newFakeOpenLibrary(t, map[string]route{"/works/OL1W.json": {200, `{"type": {"key": "/type/work"}, "title": "T"}`}})
	f.delay = 100 * time.Millisecond

	var wg sync.WaitGroup
	var failures atomic.Int32
	for range 10 {
		wg.Go(func() {
			if book, err := client.FetchBook(context.Background(), "OL1W"); err != nil || book.Title != "T" {
				failures.Add(1)
			}
		})
	}
	wg.Wait()
	if failures.Load() != 0 {
		t.Errorf("%d fetches failed", failures.Load())
	}
	if n := f.callsTo("/works/OL1W.json"); n != 1 {
		t.Errorf("%d calls for 10 concurrent fetches, want 1", n)
	}
}

func TestRateLimiterSpacesCalls(t *testing.T) {
	_, client := newFakeOpenLibrary(t, nil)
	client.limiter.SetLimit(10) // one call every 100 ms
	start := time.Now()
	for i := range 4 {
		client.FetchBook(context.Background(), fmt.Sprintf("OL%dW", i))
	}
	if elapsed := time.Since(start); elapsed < 250*time.Millisecond {
		t.Errorf("4 calls took %v, want at least 300 ms", elapsed)
	}
}
