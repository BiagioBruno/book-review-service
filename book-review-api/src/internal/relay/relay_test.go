package relay

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"book-review-api/internal/storage"
)

// fakeOutbox hands out pending messages in batches, like the real table.
type fakeOutbox struct {
	pending []storage.OutboxMessage
	calls   int
}

func (f *fakeOutbox) PublishPending(ctx context.Context, limit int, publish func(context.Context, storage.OutboxMessage) error) (int, error) {
	f.calls++
	published := 0
	for len(f.pending) > 0 && published < limit {
		if err := publish(ctx, f.pending[0]); err != nil {
			return published, err
		}
		f.pending = f.pending[1:]
		published++
	}
	return published, nil
}

type fakePublisher struct {
	err       error
	published []uint64
}

func (f *fakePublisher) Publish(_ context.Context, m storage.OutboxMessage) error {
	if f.err != nil {
		return f.err
	}
	f.published = append(f.published, m.ID)
	return nil
}

func messages(n int) []storage.OutboxMessage {
	var ms []storage.OutboxMessage
	for i := 1; i <= n; i++ {
		ms = append(ms, storage.OutboxMessage{ID: uint64(i), Type: "EnrichReview"})
	}
	return ms
}

func newTestRelay(outbox Outbox, publisher MessagePublisher) (*Relay, *bytes.Buffer) {
	var logs bytes.Buffer
	return New(outbox, publisher, time.Hour, 10, slog.New(slog.NewTextHandler(&logs, nil))), &logs
}

func TestPublishesEveryBatchUntilTheOutboxIsEmpty(t *testing.T) {
	outbox := &fakeOutbox{pending: messages(25)}
	publisher := &fakePublisher{}
	r, _ := newTestRelay(outbox, publisher)

	r.publishPending(context.Background())

	if len(publisher.published) != 25 || publisher.published[0] != 1 || publisher.published[24] != 25 {
		t.Errorf("published %v, want 1..25 in order", publisher.published)
	}
	if outbox.calls != 3 {
		t.Errorf("%d batches, want 3 (10 + 10 + 5)", outbox.calls)
	}
}

func TestStopsAtTheFirstFailureAndLogsOutagesOnce(t *testing.T) {
	outbox := &fakeOutbox{pending: messages(3)}
	publisher := &fakePublisher{err: errors.New("connection refused")}
	r, logs := newTestRelay(outbox, publisher)

	for range 3 {
		r.publishPending(context.Background())
	}
	if len(outbox.pending) != 3 {
		t.Errorf("%d messages left, want all 3 still pending", len(outbox.pending))
	}
	if outbox.calls != 3 {
		t.Errorf("%d batches, want one per round", outbox.calls)
	}
	if n := strings.Count(logs.String(), "cannot publish"); n != 1 {
		t.Errorf("outage logged %d times, want once", n)
	}

	publisher.err = nil
	r.publishPending(context.Background())
	if len(outbox.pending) != 0 || !strings.Contains(logs.String(), "publishing again") {
		t.Errorf("after recovery: %d pending, logs %q", len(outbox.pending), logs.String())
	}
}

func TestRunStopsWhenTheContextIsCancelled(t *testing.T) {
	r, _ := newTestRelay(&fakeOutbox{}, &fakePublisher{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		r.Run(ctx)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not stop")
	}
}

func TestUnknownMessageTypeIsNotPublished(t *testing.T) {
	p := NewPublisher("amqp://unused")
	err := p.Publish(context.Background(), storage.OutboxMessage{ID: 1, Type: "SomethingNew"})
	if err == nil || !strings.Contains(err.Error(), "unknown message type") {
		t.Errorf("want an unknown type error, got %v", err)
	}
}
