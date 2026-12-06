package config

import (
	"strings"
	"testing"
	"time"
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
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Consumer.URL != "amqp://rabbit:p%40ss%2Fword@localhost:5672" {
		t.Errorf("URL = %q: the password must be escaped", cfg.Consumer.URL)
	}
	if cfg.HealthAddr != ":8081" || cfg.BookCacheTTL != 7*24*time.Hour || cfg.Consumer.Concurrency != 10 ||
		cfg.OpenLibrary.Timeout != 10*time.Second || cfg.OpenLibrary.BreakerOpenTime != time.Minute ||
		cfg.OpenLibrary.RequestsPerSecond != 0.5 {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadReadsEnvironment(t *testing.T) {
	setRequired(t)
	t.Setenv("BOOK_CACHE_TTL", "1h")
	t.Setenv("CONCURRENCY", "3")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BookCacheTTL != time.Hour || cfg.Consumer.Concurrency != 3 {
		t.Errorf("environment not applied: %+v", cfg)
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("RABBITMQ_PASSWORD", "")
	t.Setenv("BOOK_CACHE_TTL", "a week")
	t.Setenv("CONCURRENCY", "0")
	_, err := Load()
	if err == nil {
		t.Fatal("want an error")
	}
	for _, key := range []string{"DB_PASSWORD", "RABBITMQ_PASSWORD", "BOOK_CACHE_TTL", "CONCURRENCY"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error does not mention %s: %v", key, err)
		}
	}
}
