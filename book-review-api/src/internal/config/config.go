// Package config reads the configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"

	"book-review-api/internal/openlibrary"
	"book-review-api/internal/storage"
)

type Config struct {
	HTTPAddr        string
	DB              storage.Config
	OpenLibrary     openlibrary.Config
	RabbitMQURL     string
	Relay           RelayConfig
	MaxPendingBooks int
	// MaxRequestsInProgress caps the requests handled at once; the others get 503.
	MaxRequestsInProgress int
}

type RelayConfig struct {
	Interval  time.Duration
	BatchSize int
}

// Load reads every setting, using defaults for tuning values. Credentials have no default.
func Load() (Config, error) {
	r := &reader{}
	cfg := Config{
		HTTPAddr: r.string("HTTP_ADDR", ":8080"),
		DB: storage.Config{
			Host:         r.string("DB_HOST", "localhost"),
			Port:         r.string("DB_PORT", "3306"),
			Name:         r.required("DB_NAME"),
			User:         r.required("DB_USER"),
			Password:     r.required("DB_PASSWORD"),
			MaxOpenConns: r.int("DB_MAX_OPEN_CONNS", 10),
		},
		OpenLibrary: openlibrary.Config{
			BaseURL:            r.string("OPENLIBRARY_BASE_URL", "https://openlibrary.org"),
			UserAgent:          r.string("OPENLIBRARY_USER_AGENT", "book-review-service"),
			Timeout:            r.duration("OPENLIBRARY_TIMEOUT", 5*time.Second),
			RequestsPerSecond:  r.float("OPENLIBRARY_REQUESTS_PER_SECOND", 0.5),
			MaxConcurrentCalls: r.int("OPENLIBRARY_MAX_CONCURRENT_CALLS", 10),
			BreakerFailures:    r.int("OPENLIBRARY_BREAKER_FAILURES", 5),
			BreakerOpenTime:    r.duration("OPENLIBRARY_BREAKER_OPEN_TIME", 30*time.Second),
		},
		RabbitMQURL: (&url.URL{
			Scheme: "amqp",
			User:   url.UserPassword(r.required("RABBITMQ_USER"), r.required("RABBITMQ_PASSWORD")),
			Host:   net.JoinHostPort(r.string("RABBITMQ_HOST", "localhost"), r.string("RABBITMQ_PORT", "5672")),
		}).String(),
		Relay: RelayConfig{
			Interval:  r.duration("RELAY_INTERVAL", 500*time.Millisecond),
			BatchSize: r.int("RELAY_BATCH_SIZE", 100),
		},
		MaxPendingBooks:       r.int("MAX_PENDING_BOOKS", 1000),
		MaxRequestsInProgress: r.int("MAX_REQUESTS_IN_PROGRESS", 500),
	}
	return cfg, r.err
}

// reader collects every problem, so a misconfiguration is reported all at once.
type reader struct {
	err error
}

func (r *reader) string(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func (r *reader) required(key string) string {
	value := os.Getenv(key)
	if value == "" {
		r.err = errors.Join(r.err, fmt.Errorf("%s is required", key))
	}
	return value
}

func (r *reader) int(key string, fallback int) int {
	value, err := strconv.Atoi(r.string(key, strconv.Itoa(fallback)))
	if err != nil || value < 1 {
		r.err = errors.Join(r.err, fmt.Errorf("%s must be a positive integer", key))
	}
	return value
}

func (r *reader) float(key string, fallback float64) float64 {
	value, err := strconv.ParseFloat(r.string(key, strconv.FormatFloat(fallback, 'f', -1, 64)), 64)
	if err != nil || value <= 0 {
		r.err = errors.Join(r.err, fmt.Errorf("%s must be a positive number", key))
	}
	return value
}

func (r *reader) duration(key string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(r.string(key, fallback.String()))
	if err != nil || value <= 0 {
		r.err = errors.Join(r.err, fmt.Errorf("%s must be a positive duration, such as 5s", key))
	}
	return value
}
