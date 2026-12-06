package consumer

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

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
		enricher: f.enricher,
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
	if acker.outcome != "ack" {
		t.Errorf("outcome %q, want ack", acker.outcome)
	}
	if f.enricher.got.WorkID != "OL262421W" || f.enricher.got.ReviewID.String() != "0193a1b2-7c3d-7e4f-8a5b-6c7d8e9f0a1b" {
		t.Errorf("task %+v", f.enricher.got)
	}
}

func TestTemporaryErrorGoesToTheRightWaitQueue(t *testing.T) {
	tests := []struct {
		headers     amqp.Table
		wantQueue   string
		wantAttempt int32
	}{
		{nil, "enrich-review.retry.30s", 2}, // first attempt: the relay sets no header
		{amqp.Table{"x-attempt": int32(2)}, "enrich-review.retry.2m", 3},
		{amqp.Table{"x-attempt": int64(3)}, "enrich-review.retry.10m", 4},
		{amqp.Table{"x-attempt": int32(4)}, "enrich-review.retry.1h", 5},
		{amqp.Table{"x-attempt": int32(57)}, "enrich-review.retry.1h", 58}, // no limit
		{amqp.Table{"x-attempt": "junk"}, "enrich-review.retry.30s", 2},
		{amqp.Table{"x-attempt": int32(-3)}, "enrich-review.retry.30s", 2},
	}
	for _, tt := range tests {
		f := newFixture()
		f.enricher.err = errors.New("open library did not answer in time")
		d, acker := delivery(validBody, tt.headers)

		f.handler.handle(context.Background(), d)

		if len(f.published) != 1 {
			t.Fatalf("headers %v: %d copies published, want 1", tt.headers, len(f.published))
		}
		p := f.published[0]
		if p.routingKey != tt.wantQueue || p.msg.Headers["x-attempt"] != tt.wantAttempt {
			t.Errorf("headers %v: sent to %s with attempt %v, want %s and %d",
				tt.headers, p.routingKey, p.msg.Headers["x-attempt"], tt.wantQueue, tt.wantAttempt)
		}
		if string(p.msg.Body) != validBody || p.msg.Type != "EnrichReview" || p.msg.MessageId != "42" ||
			p.msg.DeliveryMode != amqp.Persistent || !p.msg.Timestamp.Equal(d.Timestamp) {
			t.Errorf("the copy must keep body and properties: %+v", p.msg)
		}
		if acker.outcome != "ack" {
			t.Errorf("original %q, want ack once the copy is confirmed", acker.outcome)
		}
	}
}

func TestOriginalIsKeptWhenTheRetryCannotBeSent(t *testing.T) {
	f := newFixture()
	f.enricher.err = errors.New("open library down")
	f.publishErr = errors.New("channel closed")
	d, acker := delivery(validBody, nil)
	f.handler.handle(context.Background(), d)
	if acker.outcome != "requeue" {
		t.Errorf("outcome %q, want requeue: the message must not be lost", acker.outcome)
	}
}

func TestShutdownGivesTheMessageBack(t *testing.T) {
	f := newFixture()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	f.enricher.err = context.Canceled
	d, acker := delivery(validBody, nil)
	f.handler.handle(ctx, d)
	if acker.outcome != "requeue" || len(f.published) != 0 {
		t.Errorf("outcome %q, %d copies: want requeue and no retry", acker.outcome, len(f.published))
	}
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
			if acker.outcome != "dead-letter" {
				t.Errorf("outcome %q, want dead-letter", acker.outcome)
			}
			if f.enricher.got.WorkID != "" {
				t.Error("a bad message must not reach the enrichment")
			}
		})
	}
}

func TestPanicGoesToTheDeadLetterQueue(t *testing.T) {
	f := newFixture()
	f.enricher.panic = true
	d, acker := delivery(validBody, nil)
	f.handler.handle(context.Background(), d)
	if acker.outcome != "dead-letter" {
		t.Errorf("outcome %q, want dead-letter", acker.outcome)
	}
	if !strings.Contains(f.logs.String(), "stack=") {
		t.Error("the stack trace must be logged")
	}
}

func TestLongWaitIsLogged(t *testing.T) {
	f := newFixture()
	f.enricher.err = errors.New("open library down")
	d, _ := delivery(validBody, amqp.Table{"x-attempt": int32(30)})
	d.Timestamp = time.Now().Add(-25 * time.Hour)
	f.handler.handle(context.Background(), d)
	if !strings.Contains(f.logs.String(), "waiting for more than a day") {
		t.Errorf("logs %q", f.logs.String())
	}
}
