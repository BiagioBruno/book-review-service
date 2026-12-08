package relay

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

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

	var want []uint64
	for i := uint64(1); i <= 25; i++ {
		want = append(want, i)
	}
	assert.Equal(t, want, publisher.published, "every message, in order")
	assert.Equal(t, 3, outbox.calls, "batches: 10 + 10 + 5")
}

func TestStopsAtTheFirstFailureAndLogsOutagesOnce(t *testing.T) {
	outbox := &fakeOutbox{pending: messages(3)}
	publisher := &fakePublisher{err: errors.New("connection refused")}
	r, logs := newTestRelay(outbox, publisher)

	for range 3 {
		r.publishPending(context.Background())
	}
	assert.Len(t, outbox.pending, 3, "every message is still pending")
	assert.Equal(t, 3, outbox.calls, "one batch per round")
	assert.Equal(t, 1, strings.Count(logs.String(), "cannot publish"), "the outage is logged once")

	publisher.err = nil
	r.publishPending(context.Background())
	assert.Empty(t, outbox.pending, "after recovery")
	assert.Contains(t, logs.String(), "publishing again")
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
