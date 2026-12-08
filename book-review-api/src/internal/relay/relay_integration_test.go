//go:build integration

package relay

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"sync"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mariadb"
	"github.com/testcontainers/testcontainers-go/modules/rabbitmq"

	"book-review-api/internal/storage"
)

var (
	testDB     *sql.DB
	rabbitURL  string
	testBroker *amqp.Connection
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	db, err := mariadb.Run(ctx, "mariadb:13.1.2",
		mariadb.WithDatabase("book_review"),
		mariadb.WithUsername("book_review"),
		mariadb.WithPassword("test"),
		mariadb.WithScripts("../../../db/schema.sql"),
	)
	if err != nil {
		log.Fatalf("start MariaDB: %v", err)
	}
	host, _ := db.Host(ctx)
	port, _ := db.MappedPort(ctx, "3306/tcp")
	testDB, err = storage.Open(storage.Config{Host: host, Port: port.Port(), Name: "book_review", User: "book_review", Password: "test", MaxOpenConns: 10})
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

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
	if testBroker, err = amqp.Dial(rabbitURL); err != nil {
		log.Fatalf("connect to RabbitMQ: %v", err)
	}

	code := m.Run()
	testBroker.Close()
	testDB.Close()
	broker.Terminate(ctx)
	db.Terminate(ctx)
	os.Exit(code)
}

// addOutboxMessages writes n messages and returns their review IDs, in order.
func addOutboxMessages(t *testing.T, n int) []string {
	t.Helper()
	var ids []string
	for i := range n {
		reviewID := fmt.Sprintf("%s-%d", t.Name(), i)
		payload := fmt.Sprintf(`{"review_id": %q, "openlibrary_work_id": "OL1W"}`, reviewID)
		_, err := testDB.ExecContext(context.Background(),
			`INSERT INTO outbox_messages (message_type, payload, created_at) VALUES ('EnrichReview', ?, UTC_TIMESTAMP(6))`, payload)
		require.NoError(t, err)
		ids = append(ids, reviewID)
	}
	return ids
}

// drainQueue takes every message from the queue and returns their bodies.
func drainQueue(t *testing.T, queue string) []amqp.Delivery {
	t.Helper()
	ch, err := testBroker.Channel()
	require.NoError(t, err)
	defer ch.Close()
	var got []amqp.Delivery
	for {
		d, ok, err := ch.Get(queue, true)
		require.NoError(t, err)
		if !ok {
			return got
		}
		got = append(got, d)
	}
}

func outboxCount(t *testing.T) int {
	t.Helper()
	var n int
	require.NoError(t, testDB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM outbox_messages`).Scan(&n))
	return n
}

func TestPublishesOutboxMessagesToTheQueue(t *testing.T) {
	ctx := context.Background()
	reviewIDs := addOutboxMessages(t, 3)
	store := storage.NewStore(testDB)
	publisher := NewPublisher(rabbitURL)
	defer publisher.Close()

	published, err := store.PublishPending(ctx, 10, publisher.Publish)
	require.NoError(t, err)
	require.Equal(t, 3, published)
	assert.Equal(t, 0, outboxCount(t), "published messages are deleted from the outbox")

	got := drainQueue(t, "enrich-review")
	require.Len(t, got, 3)
	first := got[0]
	assert.Equal(t, "EnrichReview", first.Type)
	assert.Equal(t, "application/json", first.ContentType)
	assert.Equal(t, amqp.Persistent, first.DeliveryMode)
	assert.NotEmpty(t, first.MessageId)
	assert.False(t, first.Timestamp.IsZero(), "the message has a timestamp")
	assert.Equal(t, fmt.Sprintf(`{"review_id": %q, "openlibrary_work_id": "OL1W"}`, reviewIDs[0]), string(first.Body))

	published, err = store.PublishPending(ctx, 10, publisher.Publish)
	require.NoError(t, err)
	assert.Equal(t, 0, published, "nothing is published twice")
}

func TestUnroutableMessageStaysInTheOutbox(t *testing.T) {
	ctx := context.Background()
	addOutboxMessages(t, 1)
	store := storage.NewStore(testDB)
	publisher := NewPublisher(rabbitURL)
	defer publisher.Close()

	admin, err := testBroker.Channel()
	require.NoError(t, err)
	defer admin.Close()
	require.NoError(t, admin.QueueUnbind("enrich-review", "enrich-review", "book-review", nil))

	_, err = store.PublishPending(ctx, 10, publisher.Publish)
	require.ErrorIs(t, err, ErrUnroutable)
	assert.Equal(t, 1, outboxCount(t), "an unroutable message stays in the outbox")

	require.NoError(t, admin.QueueBind("enrich-review", "enrich-review", "book-review", false, nil))
	published, err := store.PublishPending(ctx, 10, publisher.Publish)
	assert.NoError(t, err, "after restoring the binding")
	assert.Equal(t, 1, published, "after restoring the binding")
	drainQueue(t, "enrich-review")
}

func TestTwoRelaysNeverPublishTheSameMessage(t *testing.T) {
	ctx := context.Background()
	addOutboxMessages(t, 60)
	store := storage.NewStore(testDB)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			publisher := NewPublisher(rabbitURL)
			defer publisher.Close()
			for {
				published, err := store.PublishPending(ctx, 5, publisher.Publish)
				if !assert.NoError(t, err) || published == 0 {
					return
				}
			}
		})
	}
	wg.Wait()

	got := drainQueue(t, "enrich-review")
	seen := map[string]bool{}
	for _, d := range got {
		assert.False(t, seen[d.MessageId], "message %s published twice", d.MessageId)
		seen[d.MessageId] = true
	}
	assert.Len(t, got, 60)
}

func TestRabbitMQDownLeavesMessagesInTheOutbox(t *testing.T) {
	ctx := context.Background()
	addOutboxMessages(t, 2)
	store := storage.NewStore(testDB)
	publisher := NewPublisher("amqp://guest:guest@127.0.0.1:1/")

	start := time.Now()
	published, err := store.PublishPending(ctx, 10, publisher.Publish)
	require.Error(t, err)
	assert.Equal(t, 0, published)
	assert.Less(t, time.Since(start), 5*time.Second, "giving up must be quick")
	assert.Equal(t, 2, outboxCount(t), "rows in the outbox")
	assert.Error(t, publisher.Ping(ctx), "Ping must fail while RabbitMQ is unreachable")

	// The same rows go out once RabbitMQ can be reached.
	working := NewPublisher(rabbitURL)
	defer working.Close()
	published, err = store.PublishPending(ctx, 10, working.Publish)
	assert.NoError(t, err, "after RabbitMQ is back")
	assert.Equal(t, 2, published, "after RabbitMQ is back")
	assert.NoError(t, working.Ping(ctx), "Ping must succeed once connected")
	drainQueue(t, "enrich-review")
}
