// Package openlibrary fetches book data from Open Library, protected by a
// timeout, a rate limiter and a circuit breaker. Concurrent requests for the
// same book share a single fetch.
package openlibrary

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/sony/gobreaker/v2"
	"golang.org/x/sync/singleflight"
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
	BaseURL           string
	UserAgent         string
	Timeout           time.Duration
	RequestsPerSecond float64
	BreakerFailures   int
	BreakerOpenTime   time.Duration
}

type Client struct {
	cfg     Config
	http    *http.Client
	limiter *rate.Limiter
	breaker *gobreaker.CircuitBreaker[response]
	fetches singleflight.Group
}

type response struct {
	status int
	body   []byte
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout:       cfg.Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		limiter: rate.NewLimiter(rate.Limit(cfg.RequestsPerSecond), 1),
		breaker: gobreaker.NewCircuitBreaker[response](gobreaker.Settings{
			Name:        "openlibrary",
			MaxRequests: 1,
			Timeout:     cfg.BreakerOpenTime,
			ReadyToTrip: func(c gobreaker.Counts) bool { return int(c.ConsecutiveFailures) >= cfg.BreakerFailures },
			// Only failures of Open Library open the circuit: not a 429, and not a
			// call stopped because the enricher is shutting down. Our own timeout is a failure.
			IsExcluded: func(err error) bool {
				var unavailable *UnavailableError
				stopped := errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
				return errors.As(err, &unavailable) || (stopped && !errors.Is(err, ErrTimeout))
			},
		}),
	}
}

// get calls Open Library and returns any answer below 500. Errors are
// ErrUpstream, ErrTimeout, *UnavailableError or the caller's context error.
func (c *Client) get(ctx context.Context, path string) (response, error) {
	resp, err := c.breaker.Execute(func() (response, error) {
		return c.do(ctx, path)
	})
	if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
		return response{}, &UnavailableError{RetryAfter: c.cfg.BreakerOpenTime}
	}
	return resp, err
}

func (c *Client) do(parent context.Context, path string) (response, error) {
	// Background work: wait for a token as long as needed. The timeout covers only the call.
	if err := c.limiter.Wait(parent); err != nil {
		return response{}, err
	}
	ctx, cancel := context.WithTimeout(parent, c.cfg.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.cfg.BaseURL+path, nil)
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
