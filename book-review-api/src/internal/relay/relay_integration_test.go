//go:build integration

package relay

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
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
		if _, err := testDB.ExecContext(context.Background(),
			`INSERT INTO outbox_messages (message_type, payload, created_at) VALUES ('EnrichReview', ?, UTC_TIMESTAMP(6))`, payload); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, reviewID)
	}
	return ids
}

// drainQueue takes every message from the queue and returns their bodies.
func drainQueue(t *testing.T, queue string) []amqp.Delivery {
	t.Helper()
	ch, err := testBroker.Channel()
	if err != nil {
		t.Fatal(err)
	}
	defer ch.Close()
	var got []amqp.Delivery
	for {
		d, ok, err := ch.Get(queue, true)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			return got
		}
		got = append(got, d)
	}
}

func outboxCount(t *testing.T) int {
	t.Helper()
	var n int
	testDB.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM outbox_messages`).Scan(&n)
	return n
}

func TestPublishesOutboxMessagesToTheQueue(t *testing.T) {
	ctx := context.Background()
	reviewIDs := addOutboxMessages(t, 3)
	store := storage.NewStore(testDB)
	publisher := NewPublisher(rabbitURL)
	defer publisher.Close()

	published, err := store.PublishPending(ctx, 10, publisher.Publish)
	if err != nil || published != 3 {
		t.Fatalf("PublishPending = %d, %v; want 3, nil", published, err)
	}
	if n := outboxCount(t); n != 0 {
		t.Errorf("%d rows left in the outbox, want 0: published messages are deleted", n)
	}

	got := drainQueue(t, "enrich-review")
	if len(got) != 3 {
		t.Fatalf("queue holds %d messages, want 3", len(got))
	}
	first := got[0]
	if first.Type != "EnrichReview" || first.ContentType != "application/json" ||
		first.DeliveryMode != amqp.Persistent || first.MessageId == "" || first.Timestamp.IsZero() {
		t.Errorf("unexpected properties: type=%q content=%q mode=%d id=%q time=%v",
			first.Type, first.ContentType, first.DeliveryMode, first.MessageId, first.Timestamp)
	}
	want := fmt.Sprintf(`{"review_id": %q, "openlibrary_work_id": "OL1W"}`, reviewIDs[0])
	if string(first.Body) != want {
		t.Errorf("body = %s, want %s", first.Body, want)
	}

	if published, err := store.PublishPending(ctx, 10, publisher.Publish); err != nil || published != 0 {
		t.Errorf("second run = %d, %v; nothing should be published twice", published, err)
	}
}

func TestUnroutableMessageStaysInTheOutbox(t *testing.T) {
	ctx := context.Background()
	addOutboxMessages(t, 1)
	store := storage.NewStore(testDB)
	publisher := NewPublisher(rabbitURL)
	defer publisher.Close()

	admin, _ := testBroker.Channel()
	defer admin.Close()
	if err := admin.QueueUnbind("enrich-review", "enrich-review", "book-review", nil); err != nil {
		t.Fatal(err)
	}

	_, err := store.PublishPending(ctx, 10, publisher.Publish)
	if !errors.Is(err, ErrUnroutable) {
		t.Fatalf("want ErrUnroutable, got %v", err)
	}
	if n := outboxCount(t); n != 1 {
		t.Errorf("%d rows in the outbox, want 1: an unroutable message must stay there", n)
	}

	if err := admin.QueueBind("enrich-review", "enrich-review", "book-review", false, nil); err != nil {
		t.Fatal(err)
	}
	if published, err := store.PublishPending(ctx, 10, publisher.Publish); err != nil || published != 1 {
		t.Errorf("after restoring the binding: %d, %v; want 1, nil", published, err)
	}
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
				if err != nil {
					t.Error(err)
					return
				}
				if published == 0 {
					return
				}
			}
		})
	}
	wg.Wait()

	got := drainQueue(t, "enrich-review")
	seen := map[string]bool{}
	for _, d := range got {
		if seen[d.MessageId] {
			t.Errorf("message %s published twice", d.MessageId)
		}
		seen[d.MessageId] = true
	}
	if len(got) != 60 {
		t.Errorf("queue holds %d messages, want 60", len(got))
	}
}

func TestRabbitMQDownLeavesMessagesInTheOutbox(t *testing.T) {
	ctx := context.Background()
	addOutboxMessages(t, 2)
	store := storage.NewStore(testDB)
	publisher := NewPublisher("amqp://guest:guest@127.0.0.1:1/")

	start := time.Now()
	published, err := store.PublishPending(ctx, 10, publisher.Publish)
	if err == nil || published != 0 {
		t.Fatalf("PublishPending = %d, %v; want 0 and an error", published, err)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("giving up took %v", time.Since(start))
	}
	if n := outboxCount(t); n != 2 {
		t.Errorf("%d rows in the outbox, want 2", n)
	}
	if publisher.Ping(ctx) == nil {
		t.Error("Ping must fail while RabbitMQ is unreachable")
	}

	// The same rows go out once RabbitMQ can be reached.
	working := NewPublisher(rabbitURL)
	defer working.Close()
	if published, err := store.PublishPending(ctx, 10, working.Publish); err != nil || published != 2 {
		t.Errorf("after RabbitMQ is back: %d, %v; want 2, nil", published, err)
	}
	if working.Ping(ctx) != nil {
		t.Error("Ping must succeed once connected")
	}
	drainQueue(t, "enrich-review")
}
