package consumer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"

	"book-review-enricher/internal/enrichment"
)

// fakeAcker records what the handler told RabbitMQ.
type fakeAcker struct {
	outcome string
}

func (f *fakeAcker) Ack(uint64, bool) error { f.outcome = "ack"; return nil }
func (f *fakeAcker) Reject(_ uint64, requeue bool) error {
	f.outcome = map[bool]string{false: "dead-letter", true: "requeue"}[requeue]
	return nil
}
func (f *fakeAcker) Nack(_ uint64, _ bool, requeue bool) error {
	f.outcome = map[bool]string{false: "dead-letter", true: "requeue"}[requeue]
	return nil
}

type fakeEnricher struct {
	err   error
	panic bool
	got   enrichment.Task
}

func (f *fakeEnricher) Enrich(_ context.Context, task enrichment.Task) error {
	if f.panic {
		panic("bug")
	}
	f.got = task
	return f.err
}

type published struct {
	routingKey string
	msg        amqp.Publishing
}

type fixture struct {
	enricher   *fakeEnricher
	published  []published
	publishErr error
	logs       bytes.Buffer
	handler    *handler
}

func newFixture() *fixture {
	f := &fixture{enricher: &fakeEnricher{}}
	f.handler = &handler{
		enrich: f.enricher.Enrich,
		publish: func(_ context.Context, key string, msg amqp.Publishing) error {
			if f.publishErr != nil {
				return f.publishErr
			}
			f.published = append(f.published, published{key, msg})
			return nil
		},
		logger: slog.New(slog.NewTextHandler(&f.logs, nil)),
	}
	return f
}

const validBody = `{"review_id": "0193a1b2-7c3d-7e4f-8a5b-6c7d8e9f0a1b", "openlibrary_work_id": "OL262421W"}`

func delivery(body string, headers amqp.Table) (amqp.Delivery, *fakeAcker) {
	acker := &fakeAcker{}
	return amqp.Delivery{
		Acknowledger: acker,
		Type:         "EnrichReview",
		MessageId:    "42",
		ContentType:  "application/json",
		Timestamp:    time.Now().Add(-time.Minute),
		Headers:      headers,
		Body:         []byte(body),
	}, acker
}

func TestSuccessIsAcknowledged(t *testing.T) {
	f := newFixture()
	d, acker := delivery(validBody, nil)
	f.handler.handle(context.Background(), d)
	assert.Equal(t, "ack", acker.outcome)
	assert.Equal(t, enrichment.Task{
		ReviewID: uuid.MustParse("0193a1b2-7c3d-7e4f-8a5b-6c7d8e9f0a1b"),
		WorkID:   "OL262421W",
	}, f.enricher.got)
}

func TestTemporaryErrorGoesToTheRightWaitQueue(t *testing.T) {
	tests := []struct {
		headers     amqp.Table
		wantQueue   string
		wantAttempt int32
	}{
		{nil, "enrich-review.retry.30s", 2}, // first attempt: the relay sets no header
		{amqp.Table{"x-attempt": int32(2)}, "enrich-review.retry.2m", 3},
		{amqp.Table{"x-attempt": int32(3)}, "enrich-review.retry.10m", 4},
		{amqp.Table{"x-attempt": int32(4)}, "enrich-review.retry.1h", 5},
		{amqp.Table{"x-attempt": int32(57)}, "enrich-review.retry.1h", 58}, // no limit
		{amqp.Table{"x-attempt": "junk"}, "enrich-review.retry.30s", 2},
		{amqp.Table{"x-attempt": int32(-3)}, "enrich-review.retry.30s", 2},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.headers), func(t *testing.T) {
			f := newFixture()
			f.enricher.err = errors.New("open library did not answer in time")
			d, acker := delivery(validBody, tt.headers)

			f.handler.handle(context.Background(), d)

			// One copy, with the same body and properties and the next attempt number.
			assert.Equal(t, []published{{tt.wantQueue, amqp.Publishing{
				Headers:      amqp.Table{"x-attempt": tt.wantAttempt},
				ContentType:  "application/json",
				DeliveryMode: amqp.Persistent,
				MessageId:    "42",
				Timestamp:    d.Timestamp,
				Type:         "EnrichReview",
				Body:         []byte(validBody),
			}}}, f.published)
			assert.Equal(t, "ack", acker.outcome, "the original is acknowledged once the copy is confirmed")
		})
	}
}

func TestTaskThatNeedsOpenLibraryGoesToTheFetchQueue(t *testing.T) {
	f := newFixture()
	f.enricher.err = enrichment.ErrNeedsFetch
	d, acker := delivery(validBody, amqp.Table{"x-attempt": int32(3)})

	f.handler.handle(context.Background(), d)

	// Moving to the fetch queue is not a failed attempt: the number stays the same.
	assert.Equal(t, []published{{"enrich-review.fetch", amqp.Publishing{
		Headers:      amqp.Table{"x-attempt": int32(3)},
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    "42",
		Timestamp:    d.Timestamp,
		Type:         "EnrichReview",
		Body:         []byte(validBody),
	}}}, f.published)
	assert.Equal(t, "ack", acker.outcome, "the original is acknowledged once the copy is confirmed")
}

func TestTaskIsKeptWhenItCannotMoveToTheFetchQueue(t *testing.T) {
	f := newFixture()
	f.enricher.err = enrichment.ErrNeedsFetch
	f.publishErr = errors.New("channel closed")
	d, acker := delivery(validBody, nil)
	f.handler.handle(context.Background(), d)
	assert.Equal(t, "requeue", acker.outcome, "the message must not be lost")
}

func TestOriginalIsKeptWhenTheRetryCannotBeSent(t *testing.T) {
	f := newFixture()
	f.enricher.err = errors.New("open library down")
	f.publishErr = errors.New("channel closed")
	d, acker := delivery(validBody, nil)
	f.handler.handle(context.Background(), d)
	assert.Equal(t, "requeue", acker.outcome, "the message must not be lost")
}

func TestShutdownGivesTheMessageBack(t *testing.T) {
	f := newFixture()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f.enricher.err = context.Canceled
	d, acker := delivery(validBody, nil)
	f.handler.handle(ctx, d)
	assert.Equal(t, "requeue", acker.outcome)
	assert.Empty(t, f.published, "no retry")
}

func TestBadMessagesGoToTheDeadLetterQueue(t *testing.T) {
	tests := []struct {
		name    string
		msgType string
		body    string
	}{
		{"unknown type", "SomethingNew", validBody},
		{"corrupt JSON", "EnrichReview", `{"review_id": `},
		{"review ID not a UUID", "EnrichReview", `{"review_id": "42", "openlibrary_work_id": "OL1W"}`},
		{"edition ID", "EnrichReview", `{"review_id": "0193a1b2-7c3d-7e4f-8a5b-6c7d8e9f0a1b", "openlibrary_work_id": "OL7353617M"}`},
		{"path in work ID", "EnrichReview", `{"review_id": "0193a1b2-7c3d-7e4f-8a5b-6c7d8e9f0a1b", "openlibrary_work_id": "../OL1W"}`},
		{"missing work ID", "EnrichReview", `{"review_id": "0193a1b2-7c3d-7e4f-8a5b-6c7d8e9f0a1b"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			d, acker := delivery(tt.body, nil)
			d.Type = tt.msgType
			f.handler.handle(context.Background(), d)
			assert.Equal(t, "dead-letter", acker.outcome)
			assert.Equal(t, enrichment.Task{}, f.enricher.got, "a bad message must not reach the enrichment")
		})
	}
}

func TestPanicGoesToTheDeadLetterQueue(t *testing.T) {
	f := newFixture()
	f.enricher.panic = true
	d, acker := delivery(validBody, nil)
	f.handler.handle(context.Background(), d)
	assert.Equal(t, "dead-letter", acker.outcome)
	assert.Contains(t, f.logs.String(), "stack=", "the stack trace must be logged")
}
