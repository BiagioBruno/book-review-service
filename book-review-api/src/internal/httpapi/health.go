package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type healthResponse struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

// health reports unavailable only when the API cannot serve requests, that is
// without the database. Without RabbitMQ it still accepts reviews: it is degraded.
func (h *handler) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	resp := healthResponse{Status: "ok", Checks: map[string]string{"database": "ok", "rabbitmq": "ok"}}
	status := http.StatusOK
	if err := h.broker.Ping(ctx); err != nil {
		h.requestLogger(c).Warn("health check: rabbitmq unavailable", "error", err)
		resp.Status, resp.Checks["rabbitmq"] = "degraded", "unavailable"
	}
	if err := h.db.Ping(ctx); err != nil {
		h.requestLogger(c).Warn("health check: database unavailable", "error", err)
		resp.Status, resp.Checks["database"] = "unavailable", "unavailable"
		status = http.StatusServiceUnavailable
	}
	c.JSON(status, resp)
}
