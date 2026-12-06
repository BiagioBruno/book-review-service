// Package openlibrary is a small client for the Open Library API, protected by a
// timeout, a rate limiter, a bulkhead and a circuit breaker.
package openlibrary

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/sony/gobreaker/v2"
	"golang.org/x/time/rate"
)

const maxResponseBytes = 2 << 20

var (
	ErrUpstream = errors.New("open library returned an error")
	ErrTimeout  = errors.New("open library did not answer in time")
)

// UnavailableError means the call was not made, or was refused, and can be
// tried again after RetryAfter.
type UnavailableError struct {
	RetryAfter time.Duration
}

func (e *UnavailableError) Error() string {
	return "open library is temporarily unavailable"
}

type Config struct {
	BaseURL            string
	UserAgent          string
	Timeout            time.Duration
	RequestsPerSecond  float64
	MaxConcurrentCalls int
	BreakerFailures    int
	BreakerOpenTime    time.Duration
}

type Client struct {
	cfg     Config
	http    *http.Client
	limiter *rate.Limiter
	slots   chan struct{}
	breaker *gobreaker.CircuitBreaker[response]
}

type response struct {
	status int
	body   []byte
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: cfg.Timeout,
			// An edition ID would be redirected to a different resource: never follow redirects.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		limiter: rate.NewLimiter(rate.Limit(cfg.RequestsPerSecond), 1),
		slots:   make(chan struct{}, cfg.MaxConcurrentCalls),
		breaker: gobreaker.NewCircuitBreaker[response](gobreaker.Settings{
			Name:        "openlibrary",
			MaxRequests: 1,
			Timeout:     cfg.BreakerOpenTime,
			ReadyToTrip: func(c gobreaker.Counts) bool { return int(c.ConsecutiveFailures) >= cfg.BreakerFailures },
			// Only failures of Open Library open the circuit: not our own limits, and not
			// requests the caller gave up on. Our own timeout is a failure.
			IsExcluded: func(err error) bool {
				var unavailable *UnavailableError
				callerGaveUp := errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
				return errors.As(err, &unavailable) || (callerGaveUp && !errors.Is(err, ErrTimeout))
			},
		}),
	}
}

// get calls Open Library and returns any answer below 500. Errors are
// ErrUpstream, ErrTimeout, *UnavailableError or the caller's context error.
func (c *Client) get(ctx context.Context, path string, query url.Values) (response, error) {
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return response{}, &UnavailableError{RetryAfter: time.Second}
	}

	resp, err := c.breaker.Execute(func() (response, error) {
		return c.do(ctx, path, query)
	})
	if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
		return response{}, &UnavailableError{RetryAfter: c.cfg.BreakerOpenTime}
	}
	return resp, err
}

func (c *Client) do(parent context.Context, path string, query url.Values) (response, error) {
	ctx, cancel := context.WithTimeout(parent, c.cfg.Timeout)
	defer cancel()

	// Wait fails at once if the wait would not end before the timeout.
	if err := c.limiter.Wait(ctx); err != nil {
		if parent.Err() != nil {
			return response{}, parent.Err()
		}
		return response{}, &UnavailableError{RetryAfter: time.Second}
	}

	target := c.cfg.BaseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return response{}, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "application/json")

	httpResp, err := c.http.Do(req)
	if err != nil {
		return response{}, classifyRequestError(parent, err)
	}
	defer httpResp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(httpResp.Body, maxResponseBytes))
	if err != nil {
		return response{}, classifyRequestError(parent, err)
	}

	switch {
	case httpResp.StatusCode == http.StatusTooManyRequests:
		return response{}, &UnavailableError{RetryAfter: retryAfter(httpResp.Header.Get("Retry-After"))}
	case httpResp.StatusCode >= 500:
		return response{}, fmt.Errorf("%w: status %d", ErrUpstream, httpResp.StatusCode)
	}
	return response{status: httpResp.StatusCode, body: body}, nil
}

func classifyRequestError(parent context.Context, err error) error {
	if parent.Err() != nil {
		return parent.Err()
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return fmt.Errorf("%w: %w", ErrTimeout, err)
	}
	return fmt.Errorf("%w: %w", ErrUpstream, err)
}

func retryAfter(header string) time.Duration {
	if seconds, err := strconv.Atoi(header); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	return time.Second
}
