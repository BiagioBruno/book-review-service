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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.status, body.Status)
			assert.Equal(t, map[string]string{"database": tt.database, "rabbitmq": tt.amqp}, body.Checks)
		})
	}
}

func TestOtherPathsAreNotFound(t *testing.T) {
	h := Handler(fakeChecker{}, fakeChecker{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
