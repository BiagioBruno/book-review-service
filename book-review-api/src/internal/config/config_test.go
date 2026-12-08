package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("DB_NAME", "book_review")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("RABBITMQ_USER", "rabbit")
	t.Setenv("RABBITMQ_PASSWORD", "p@ss/word")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "amqp://rabbit:p%40ss%2Fword@localhost:5672", cfg.RabbitMQURL, "the password must be escaped")
	assert.Equal(t, 500*time.Millisecond, cfg.Relay.Interval)
	assert.Equal(t, 100, cfg.Relay.BatchSize)
	assert.Equal(t, 1000, cfg.MaxPendingBooks)
	assert.Equal(t, 500, cfg.MaxRequestsInProgress)
	assert.Equal(t, ":8080", cfg.HTTPAddr)
	assert.Equal(t, 5*time.Second, cfg.OpenLibrary.Timeout)
	assert.Equal(t, 0.5, cfg.OpenLibrary.RequestsPerSecond)
	assert.Equal(t, 30*time.Second, cfg.OpenLibrary.BreakerOpenTime)
}

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("DB_NAME", "book_review")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("RABBITMQ_USER", "rabbit")
	t.Setenv("RABBITMQ_PASSWORD", "secret")
	t.Setenv("OPENLIBRARY_TIMEOUT", "2s")
	t.Setenv("OPENLIBRARY_REQUESTS_PER_SECOND", "1.5")
	t.Setenv("MAX_PENDING_BOOKS", "50")
	t.Setenv("MAX_REQUESTS_IN_PROGRESS", "20")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 2*time.Second, cfg.OpenLibrary.Timeout)
	assert.Equal(t, 1.5, cfg.OpenLibrary.RequestsPerSecond)
	assert.Equal(t, 50, cfg.MaxPendingBooks)
	assert.Equal(t, 20, cfg.MaxRequestsInProgress)
}

func TestLoadReportsEveryProblem(t *testing.T) {
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("RABBITMQ_PASSWORD", "")
	t.Setenv("OPENLIBRARY_TIMEOUT", "soon")
	t.Setenv("DB_MAX_OPEN_CONNS", "0")

	_, err := Load()
	require.Error(t, err)
	for _, key := range []string{"DB_NAME", "DB_USER", "DB_PASSWORD", "RABBITMQ_PASSWORD", "OPENLIBRARY_TIMEOUT", "DB_MAX_OPEN_CONNS"} {
		assert.ErrorContains(t, err, key)
	}
}
