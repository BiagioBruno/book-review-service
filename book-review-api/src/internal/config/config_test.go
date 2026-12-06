package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("DB_NAME", "book_review")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("RABBITMQ_USER", "rabbit")
	t.Setenv("RABBITMQ_PASSWORD", "p@ss/word")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RabbitMQURL != "amqp://rabbit:p%40ss%2Fword@localhost:5672" {
		t.Errorf("RabbitMQURL = %q: the password must be escaped", cfg.RabbitMQURL)
	}
	if cfg.Relay.Interval != 500*time.Millisecond || cfg.Relay.BatchSize != 100 {
		t.Errorf("relay defaults: %+v", cfg.Relay)
	}
	if cfg.HTTPAddr != ":8080" || cfg.OpenLibrary.Timeout != 5*time.Second ||
		cfg.OpenLibrary.RequestsPerSecond != 0.5 || cfg.OpenLibrary.BreakerOpenTime != 30*time.Second {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("DB_NAME", "book_review")
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("RABBITMQ_USER", "rabbit")
	t.Setenv("RABBITMQ_PASSWORD", "secret")
	t.Setenv("OPENLIBRARY_TIMEOUT", "2s")
	t.Setenv("OPENLIBRARY_REQUESTS_PER_SECOND", "1.5")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.OpenLibrary.Timeout != 2*time.Second || cfg.OpenLibrary.RequestsPerSecond != 1.5 {
		t.Errorf("environment not applied: %+v", cfg.OpenLibrary)
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("RABBITMQ_PASSWORD", "")
	t.Setenv("OPENLIBRARY_TIMEOUT", "soon")
	t.Setenv("DB_MAX_OPEN_CONNS", "0")

	_, err := Load()
	if err == nil {
		t.Fatal("want an error")
	}
	for _, key := range []string{"DB_NAME", "DB_USER", "DB_PASSWORD", "RABBITMQ_PASSWORD", "OPENLIBRARY_TIMEOUT", "DB_MAX_OPEN_CONNS"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error does not mention %s: %v", key, err)
		}
	}
}
