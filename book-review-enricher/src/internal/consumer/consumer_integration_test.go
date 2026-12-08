//go:build integration

package consumer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/rabbitmq"

	"book-review-enricher/internal/enrichment"
)

var (
	rabbitURL string
	admin     *amqp.Channel
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	broker, err := rabbitmq.Run(ctx, "rabbitmq:4.4.1-management",
		testcontainers.WithFiles(testcontainers.ContainerFile{
			HostFilePath:      "../../../../rabbitmq/queues.json",
			ContainerFilePath: "/tmp/queues.json",
			FileMode:          0o644,
		}),
	)
	if err != nil {
		log.Fatalf("start RabbitMQ: %v", err)
	}
	if code, _, err := broker.Exec(ctx, []string{"rabbitmqctl", "import_definitions", "/tmp/queues.json"}); err != nil || code != 0 {
		log.Fatalf("import the RabbitMQ queues: code %d, %v", code, err)
	}
	rabbitURL, _ = broker.AmqpURL(ctx)
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	if admin, err = conn.Channel(); err != nil {
		log.Fatalf("channel: %v", err)
	}

	code := m.Run()
	conn.Close()
	broker.Terminate(ctx)
	os.Exit(code)
}

// scriptedEnricher succeeds, fails or takes its time depending on the work ID.
type scriptedEnricher struct {
	mu   sync.Mutex
	done []string
}

// EnrichFromCopy sends OL4W, a book not stored yet, to the fetch queue.
func (s *scriptedEnricher) EnrichFromCopy(ctx context.Context, task enrichment.Task) error {
	if task.WorkID == "OL4W" {
		return enrichment.ErrNeedsFetch
	}
	return s.Enrich(ctx, task)
}

func (s *scriptedEnricher) Enrich(ctx context.Context, task enrichment.Task) error {
	switch task.WorkID {
	case "OL2W":
		return errors.New("open library did not answer in time")
	case "OL3W":
		select {
		case <-time.After(500 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.done = append(s.done, task.WorkID)
	return nil
}

func (s *scriptedEnricher) completed() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.done...)
}

func send(t *testing.T, msgType, workID string) {
	t.Helper()
	body := fmt.Sprintf(`{"review_id": "0193a1b2-7c3d-7e4f-8a5b-6c7d8e9f0a1b", "openlibrary_work_id": %q}`, workID)
	err := admin.PublishWithContext(context.Background(), "book-review", "enrich-review", true, false, amqp.Publishing{
		Type: msgType, MessageId: workID, ContentType: "application/json", DeliveryMode: amqp.Persistent,
		Timestamp: time.Now(), Body: []byte(body),
	})
	require.NoError(t, err)
}

func startConsumer(t *testing.T, enricher Enricher, grace time.Duration) (*Consumer, context.CancelFunc, chan struct{}) {
	t.Helper()
	c := New(Config{URL: rabbitURL, Concurrency: 3, FetchConcurrency: 1, ShutdownGrace: grace}, enricher, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		c.Run(ctx)
		close(stopped)
	}()
	eventually(t, func() bool { return c.Ping(ctx) == nil }, "consumer connected")
	return c, cancel, stopped
}

func eventually(t *testing.T, cond func() bool, what string) {
	t.Helper()
	for range 100 {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for: %s", what)
}

// take removes every message from a queue.
func take(t *testing.T, queue string) []amqp.Delivery {
	t.Helper()
	var got []amqp.Delivery
	for {
		d, ok, err := admin.Get(queue, true)
		require.NoError(t, err)
		if !ok {
			return got
		}
		got = append(got, d)
	}
}

func TestEachOutcomeEndsInTheRightQueue(t *testing.T) {
	enricher := &scriptedEnricher{}
	_, cancel, stopped := startConsumer(t, enricher, time.Second)

	send(t, "EnrichReview", "OL1W") // completed
	send(t, "EnrichReview", "OL2W") // temporary error
	send(t, "SomethingNew", "OL1W") // bug: unknown type
	send(t, "EnrichReview", "OL1M") // bug: not a work ID

	var waiting, dead []amqp.Delivery
	eventually(t, func() bool {
		waiting = append(waiting, take(t, "enrich-review.retry.30s")...)
		dead = append(dead, take(t, "enrich-review.dlq")...)
		return len(waiting) == 1 && len(dead) == 2 && len(enricher.completed()) == 1
	}, "messages routed")

	assert.Equal(t, "OL2W", waiting[0].MessageId, "message in the wait queue")
	assert.Equal(t, int32(2), waiting[0].Headers["x-attempt"])
	cancel()
	<-stopped
	assert.Empty(t, take(t, "enrich-review"), "every message must be acknowledged")
}

func TestTaskThatNeedsOpenLibraryIsCompletedFromTheFetchQueue(t *testing.T) {
	enricher := &scriptedEnricher{}
	_, cancel, stopped := startConsumer(t, enricher, time.Second)

	send(t, "EnrichReview", "OL4W")

	eventually(t, func() bool { return len(enricher.completed()) == 1 }, "task completed")
	assert.Equal(t, []string{"OL4W"}, enricher.completed())
	cancel()
	<-stopped
	assert.Empty(t, take(t, "enrich-review"), "main queue")
	assert.Empty(t, take(t, "enrich-review.fetch"), "fetch queue")
}

func TestShutdownFinishesTasksInProgress(t *testing.T) {
	enricher := &scriptedEnricher{}
	c, cancel, stopped := startConsumer(t, enricher, 5*time.Second)
	send(t, "EnrichReview", "OL3W") // takes 500 ms
	time.Sleep(100 * time.Millisecond)

	cancel()
	<-stopped
	assert.Equal(t, []string{"OL3W"}, enricher.completed(), "the task in progress must finish")
	assert.Error(t, c.Ping(context.Background()), "Ping must fail once the consumer has stopped")
	assert.Empty(t, take(t, "enrich-review"), "the finished task must be acknowledged")
}

func TestSlowTaskIsGivenBackAfterTheGracePeriod(t *testing.T) {
	enricher := &scriptedEnricher{}
	_, cancel, stopped := startConsumer(t, enricher, 50*time.Millisecond)
	send(t, "EnrichReview", "OL3W")
	time.Sleep(100 * time.Millisecond)

	cancel()
	<-stopped
	assert.Empty(t, enricher.completed())
	var back []amqp.Delivery
	eventually(t, func() bool {
		back = append(back, take(t, "enrich-review")...)
		return len(back) == 1
	}, "message back in the main queue")
}

func TestMissingQueueIsReported(t *testing.T) {
	c := New(Config{URL: rabbitURL, Concurrency: 1, FetchConcurrency: 1, ShutdownGrace: time.Second}, &scriptedEnricher{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, err := admin.QueueDelete("enrich-review.retry.1h", false, false, false)
	require.NoError(t, err)
	defer admin.QueueDeclare("enrich-review.retry.1h", true, false, false, false, amqp.Table{
		"x-queue-type": "quorum", "x-message-ttl": 3600000, "x-dead-letter-exchange": "book-review",
		"x-dead-letter-routing-key": "enrich-review", "x-dead-letter-strategy": "at-least-once", "x-overflow": "reject-publish",
	})

	require.Error(t, c.consume(context.Background()), "the missing queue must be reported")
	assert.Error(t, c.Ping(context.Background()), "Ping must fail when the consumer could not start")
}

func TestUnreachableRabbitMQ(t *testing.T) {
	c := New(Config{URL: "amqp://guest:guest@127.0.0.1:1/", Concurrency: 1, ShutdownGrace: time.Second}, &scriptedEnricher{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	start := time.Now()
	require.Error(t, c.consume(context.Background()))
	assert.Less(t, time.Since(start), 5*time.Second, "giving up must be quick")
}
