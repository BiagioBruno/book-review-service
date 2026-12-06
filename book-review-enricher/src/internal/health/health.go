// Package health serves the enricher's health check. The enricher cannot work
// without the database or RabbitMQ, so either one down makes it unavailable.
package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type Checker interface {
	Ping(ctx context.Context) error
}

type response struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

func Handler(db, broker Checker, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		resp := response{Status: "ok", Checks: map[string]string{"database": "ok", "rabbitmq": "ok"}}
		status := http.StatusOK
		for name, checker := range map[string]Checker{"database": db, "rabbitmq": broker} {
			if err := checker.Ping(ctx); err != nil {
				logger.Warn("health check: "+name+" unavailable", "error", err)
				resp.Status, resp.Checks[name] = "unavailable", "unavailable"
				status = http.StatusServiceUnavailable
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(resp)
	})
	return mux
}
