// Package relay moves the messages saved in the outbox table to RabbitMQ.
package relay

import (
	"context"
	"log/slog"
	"time"

	"book-review-api/internal/storage"
)

type Outbox interface {
	PublishPending(ctx context.Context, limit int, publish func(context.Context, storage.OutboxMessage) error) (int, error)
}

type MessagePublisher interface {
	Publish(ctx context.Context, m storage.OutboxMessage) error
}

type Relay struct {
	outbox    Outbox
	publisher MessagePublisher
	interval  time.Duration
	batchSize int
	logger    *slog.Logger
	failing   bool
}

func New(outbox Outbox, publisher MessagePublisher, interval time.Duration, batchSize int, logger *slog.Logger) *Relay {
	return &Relay{outbox: outbox, publisher: publisher, interval: interval, batchSize: batchSize, logger: logger}
}

// Run publishes pending messages every interval until ctx is cancelled.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		r.publishPending(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// publishPending sends batches until the outbox is empty or a batch fails.
func (r *Relay) publishPending(ctx context.Context) {
	for ctx.Err() == nil {
		published, err := r.outbox.PublishPending(ctx, r.batchSize, r.publisher.Publish)
		if published > 0 {
			r.logger.Info("outbox messages published", "count", published)
		}
		r.reportFailure(err)
		if err != nil || published < r.batchSize {
			return
		}
	}
}

// reportFailure logs only changes, so an outage is not logged twice a second.
func (r *Relay) reportFailure(err error) {
	switch {
	case err != nil && !r.failing:
		r.logger.Error("outbox relay cannot publish, will keep trying", "error", err)
	case err == nil && r.failing:
		r.logger.Info("outbox relay is publishing again")
	}
	r.failing = err != nil
}
