package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"book-review-enricher/internal/enrichment"
)

const (
	messageType   = "EnrichReview"
	attemptHeader = "x-attempt"
)

// waitQueues holds the delay after each failed attempt; the last one repeats with no limit.
var waitQueues = []struct {
	name  string
	delay time.Duration
}{
	{"enrich-review.retry.30s", 30 * time.Second},
	{"enrich-review.retry.2m", 2 * time.Minute},
	{"enrich-review.retry.10m", 10 * time.Minute},
	{"enrich-review.retry.1h", time.Hour},
}

var workIDPattern = regexp.MustCompile(`^OL[0-9]{1,17}W$`)

type Enricher interface {
	Enrich(ctx context.Context, task enrichment.Task) error
	EnrichFromCopy(ctx context.Context, task enrichment.Task) error
}

// handler turns the outcome of an enrichment into what RabbitMQ must do with the message.
type handler struct {
	// enrich is Enrich for the fetch queue and EnrichFromCopy for the main one.
	enrich func(ctx context.Context, task enrichment.Task) error
	// publish sends a message and returns once RabbitMQ has confirmed it.
	publish func(ctx context.Context, routingKey string, msg amqp.Publishing) error
	logger  *slog.Logger
}

// handle acknowledges, delays or dead-letters the message. Ack errors are not
// checked: they mean the channel is gone, and RabbitMQ will deliver the message again.
func (h *handler) handle(ctx context.Context, d amqp.Delivery) {
	log := h.logger.With("message_id", d.MessageId)
	defer func() {
		if p := recover(); p != nil {
			log.Error("panic while processing a message, moving it to the dead-letter queue",
				"panic", fmt.Sprint(p), "stack", string(debug.Stack()))
			_ = d.Reject(false)
		}
	}()

	task, err := decode(d)
	if err != nil {
		log.Error("unprocessable message, moving it to the dead-letter queue", "error", err)
		_ = d.Reject(false)
		return
	}

	log = log.With("review_id", task.ReviewID, "work_id", task.WorkID)
	err = h.enrich(ctx, task)
	switch {
	case err == nil:
		_ = d.Ack(false)
	case ctx.Err() != nil:
		// Shutting down: the message goes back to the queue for the next run.
		_ = d.Nack(false, true)
	case errors.Is(err, enrichment.ErrNeedsFetch):
		if h.passOn(ctx, d, fetchQueue, attemptOf(d), log) {
			log.Info("book not stored yet, passed to the fetch queue")
		}
	default:
		h.retryLater(ctx, d, log, err)
	}
}

// retryLater sends the task to the right wait queue, which gives it back to
// the main queue after its delay.
func (h *handler) retryLater(ctx context.Context, d amqp.Delivery, log *slog.Logger, cause error) {
	attempt := attemptOf(d)
	wait := waitQueues[min(int(attempt), len(waitQueues))-1]
	if h.passOn(ctx, d, wait.name, attempt+1, log) {
		log.Warn("enrichment failed, retrying later", "attempt", attempt, "retry_in", wait.delay.String(), "error", cause)
	}
}

// passOn sends a copy of the message to another queue and acknowledges the
// original only after RabbitMQ has confirmed the copy. A crash in between
// leaves a duplicate, which the enrichment ignores.
func (h *handler) passOn(ctx context.Context, d amqp.Delivery, routingKey string, attempt int32, log *slog.Logger) bool {
	err := h.publish(ctx, routingKey, amqp.Publishing{
		Headers:      amqp.Table{attemptHeader: attempt},
		ContentType:  d.ContentType,
		DeliveryMode: amqp.Persistent,
		Type:         d.Type,
		MessageId:    d.MessageId,
		Timestamp:    d.Timestamp, // creation time of the task, kept across queues
		Body:         d.Body,
	})
	if err != nil {
		log.Error("cannot pass the task on, the message goes back to the queue", "queue", routingKey, "error", err)
		_ = d.Nack(false, true)
		return false
	}
	_ = d.Ack(false)
	return true
}

func decode(d amqp.Delivery) (enrichment.Task, error) {
	if d.Type != messageType {
		return enrichment.Task{}, fmt.Errorf("unknown message type %q", d.Type)
	}
	var body struct {
		ReviewID string `json:"review_id"`
		WorkID   string `json:"openlibrary_work_id"`
	}
	if err := json.Unmarshal(d.Body, &body); err != nil {
		return enrichment.Task{}, fmt.Errorf("unreadable body: %w", err)
	}
	reviewID, err := uuid.Parse(body.ReviewID)
	if err != nil {
		return enrichment.Task{}, errors.New("review_id is not a UUID")
	}
	if !workIDPattern.MatchString(body.WorkID) {
		return enrichment.Task{}, errors.New("openlibrary_work_id is not an Open Library work ID")
	}
	return enrichment.Task{ReviewID: reviewID, WorkID: body.WorkID}, nil
}

// attemptOf returns the number of this attempt. The relay does not set the
// header, so its absence, or a value that makes no sense, means the first attempt.
func attemptOf(d amqp.Delivery) int32 {
	n, _ := d.Headers[attemptHeader].(int32)
	return max(n, 1)
}
