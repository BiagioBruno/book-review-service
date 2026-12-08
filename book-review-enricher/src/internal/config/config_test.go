package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setRequired(t *testing.T) {
	t.Setenv("DB_NAME", "book_review")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("RABBITMQ_USER", "rabbit")
	t.Setenv("RABBITMQ_PASSWORD", "p@ss/word")
}

func TestLoadUsesDefaults(t *testing.T) {
	setRequired(t)
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "amqp://rabbit:p%40ss%2Fword@localhost:5672", cfg.Consumer.URL, "the password must be escaped")
	assert.Equal(t, ":8081", cfg.HealthAddr)
	assert.Equal(t, 7*24*time.Hour, cfg.BookCacheTTL)
	assert.Equal(t, 10, cfg.Consumer.Concurrency)
	assert.Equal(t, 2, cfg.Consumer.FetchConcurrency)
	assert.Equal(t, 10*time.Second, cfg.OpenLibrary.Timeout)
	assert.Equal(t, time.Minute, cfg.OpenLibrary.BreakerOpenTime)
	assert.Equal(t, 0.5, cfg.OpenLibrary.RequestsPerSecond)
}

func TestLoadReadsEnvironment(t *testing.T) {
	setRequired(t)
	t.Setenv("BOOK_CACHE_TTL", "1h")
	t.Setenv("CONCURRENCY", "3")
	t.Setenv("FETCH_CONCURRENCY", "1")
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, time.Hour, cfg.BookCacheTTL)
	assert.Equal(t, 3, cfg.Consumer.Concurrency)
	assert.Equal(t, 1, cfg.Consumer.FetchConcurrency)
}

func TestLoadReportsEveryProblem(t *testing.T) {
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("RABBITMQ_PASSWORD", "")
	t.Setenv("BOOK_CACHE_TTL", "a week")
	t.Setenv("CONCURRENCY", "0")
	_, err := Load()
	require.Error(t, err)
	for _, key := range []string{"DB_PASSWORD", "RABBITMQ_PASSWORD", "BOOK_CACHE_TTL", "CONCURRENCY"} {
		assert.ErrorContains(t, err, key)
	}
}
