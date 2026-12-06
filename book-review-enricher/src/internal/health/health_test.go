package health

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeChecker struct{ err error }

func (f fakeChecker) Ping(context.Context) error { return f.err }

func TestHealth(t *testing.T) {
	down := errors.New("connection refused")
	tests := []struct {
		name           string
		db, broker     error
		code           int
		status         string
		database, amqp string
	}{
		{"all up", nil, nil, http.StatusOK, "ok", "ok", "ok"},
		{"database down", down, nil, http.StatusServiceUnavailable, "unavailable", "unavailable", "ok"},
		// Unlike the API, the enricher cannot do anything without RabbitMQ.
		{"rabbitmq down", nil, down, http.StatusServiceUnavailable, "unavailable", "ok", "unavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := Handler(fakeChecker{tt.db}, fakeChecker{tt.broker}, slog.New(slog.NewTextHandler(io.Discard, nil)))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/healthz", nil))

			var body response
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tt.code || body.Status != tt.status || body.Checks["database"] != tt.database || body.Checks["rabbitmq"] != tt.amqp {
				t.Errorf("got %d %+v", rec.Code, body)
			}
		})
	}
}

func TestOtherPathsAreNotFound(t *testing.T) {
	h := Handler(fakeChecker{}, fakeChecker{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("status %d, want 404", rec.Code)
	}
}
