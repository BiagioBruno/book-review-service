// Package consumer receives enrichment tasks from RabbitMQ and hands them to
// the enrichment logic, a few at a time. Tasks start in the main queue, where
// the reviews of stored books are completed at once. A task whose book must be
// fetched from Open Library moves to the fetch queue, which a few workers
// empty at the pace Open Library allows, so it never holds up the others.
package consumer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"book-review-enricher/internal/enrichment"
)

const (
	exchange        = "book-review"
	queue           = "enrich-review"
	fetchQueue      = "enrich-review.fetch"
	deadLetterQueue = "enrich-review.dlq"
	consumerTag     = "book-review-enricher"
	connectTimeout  = 3 * time.Second
	publishTimeout  = 5 * time.Second
	reconnectDelay  = 5 * time.Second
)

var errUnroutable = errors.New("no queue accepted the message")

type Config struct {
	URL string
	// Concurrency is the number of workers on the main queue, FetchConcurrency
	// on the fetch queue.
	Concurrency      int
	FetchConcurrency int
	// ShutdownGrace is how long tasks in progress may take to finish on shutdown.
	ShutdownGrace time.Duration
}

type Consumer struct {
	cfg       Config
	enricher  Enricher
	logger    *slog.Logger
	connected atomic.Bool
	failing   bool
}

func New(cfg Config, enricher Enricher, logger *slog.Logger) *Consumer {
	return &Consumer{cfg: cfg, enricher: enricher, logger: logger}
}

// Ping reports whether the consumer is connected and receiving tasks.
func (c *Consumer) Ping(context.Context) error {
	if !c.connected.Load() {
		return errors.New("not consuming from rabbitmq")
	}
	return nil
}

// Run consumes until ctx is cancelled, connecting again whenever the connection is lost.
func (c *Consumer) Run(ctx context.Context) {
	for {
		err := c.consume(ctx)
		if ctx.Err() != nil {
			return
		}
		// Log only changes, not every attempt during an outage.
		if !c.failing {
			c.logger.Error("cannot consume from rabbitmq, will keep trying", "error", err)
			c.failing = true
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(reconnectDelay):
		}
	}
}

func (c *Consumer) consume(ctx context.Context) error {
	conn, err := amqp.DialConfig(c.cfg.URL, amqp.Config{
		Dial:      amqp.DefaultDial(connectTimeout),
		Heartbeat: 10 * time.Second,
		Locale:    "en_US",
	})
	if err != nil {
		return err
	}
	defer conn.Close()
	closed := conn.NotifyClose(make(chan *amqp.Error, 1))

	if err := checkTopology(conn); err != nil {
		return err
	}
	publisher, err := newPublisher(conn)
	if err != nil {
		return err
	}
	tasks, err := subscribe(conn, queue, c.cfg.Concurrency)
	if err != nil {
		return err
	}
	fetches, err := subscribe(conn, fetchQueue, c.cfg.FetchConcurrency)
	if err != nil {
		return err
	}

	c.connected.Store(true)
	defer c.connected.Store(false)
	if c.failing {
		c.logger.Info("consuming from rabbitmq again")
		c.failing = false
	} else {
		c.logger.Info("consuming from rabbitmq", "concurrency", c.cfg.Concurrency, "fetch_concurrency", c.cfg.FetchConcurrency)
	}

	// Tasks in progress are not stopped by shutdown at once: they get a grace period.
	workCtx, stopWork := context.WithCancel(context.WithoutCancel(ctx))
	defer stopWork()
	var workers sync.WaitGroup
	start := func(deliveries <-chan amqp.Delivery, count int, enrich func(context.Context, enrichment.Task) error) {
		h := &handler{enrich: enrich, publish: publisher.publish, logger: c.logger}
		for range count {
			workers.Go(func() {
				for d := range deliveries {
					h.handle(workCtx, d)
				}
			})
		}
	}
	start(tasks.deliveries, c.cfg.Concurrency, c.enricher.EnrichFromCopy)
	start(fetches.deliveries, c.cfg.FetchConcurrency, c.enricher.Enrich)

	select {
	case <-ctx.Done():
		// No new tasks; the ones received are finished, or given back if they take too long.
		_ = tasks.ch.Cancel(consumerTag, false)
		_ = fetches.ch.Cancel(consumerTag, false)
		done := make(chan struct{})
		go func() {
			workers.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(c.cfg.ShutdownGrace):
			stopWork()
			<-done
		}
		return nil
	case err := <-closed:
		workers.Wait()
		if err == nil {
			return errors.New("rabbitmq connection closed")
		}
		return err
	}
}

type subscription struct {
	ch         *amqp.Channel
	deliveries <-chan amqp.Delivery
}

// subscribe consumes a queue on its own channel, with at most one
// unacknowledged message per worker.
func subscribe(conn *amqp.Connection, name string, workers int) (subscription, error) {
	ch, err := conn.Channel()
	if err != nil {
		return subscription{}, err
	}
	if err := ch.Qos(workers, 0, false); err != nil {
		return subscription{}, err
	}
	deliveries, err := ch.Consume(name, consumerTag, false, false, false, false, nil)
	if err != nil {
		return subscription{}, err
	}
	return subscription{ch: ch, deliveries: deliveries}, nil
}

// checkTopology makes sure every queue the enricher uses exists. RabbitMQ
// creates them from rabbitmq/queues.json; a missing one is a deployment error.
func checkTopology(conn *amqp.Connection) error {
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	names := []string{queue, fetchQueue, deadLetterQueue}
	for _, w := range waitQueues {
		names = append(names, w.name)
	}
	for _, name := range names {
		// A failed passive declare closes the channel, so stop at the first one.
		if _, err := ch.QueueDeclarePassive(name, true, false, false, false, nil); err != nil {
			return fmt.Errorf("queue %s: %w", name, err)
		}
	}
	return nil
}

// publisher sends retry copies on its own channel, with confirms. The
// mandatory flag makes an unroutable copy come back instead of being lost.
type publisher struct {
	mu      sync.Mutex
	ch      *amqp.Channel
	returns chan amqp.Return
}

func newPublisher(conn *amqp.Connection) (*publisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	if err := ch.Confirm(false); err != nil {
		return nil, err
	}
	return &publisher{ch: ch, returns: ch.NotifyReturn(make(chan amqp.Return, 1))}, nil
}

func (p *publisher) publish(ctx context.Context, routingKey string, msg amqp.Publishing) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()

	confirm, err := p.ch.PublishWithDeferredConfirmWithContext(ctx, exchange, routingKey, true, false, msg)
	if err != nil {
		return err
	}
	acked, err := confirm.WaitContext(ctx)
	if err != nil {
		return err
	}
	// RabbitMQ sends a returned message before its confirmation, so it is already here.
	select {
	case returned := <-p.returns:
		return fmt.Errorf("%w: %s (%s)", errUnroutable, routingKey, returned.ReplyText)
	default:
	}
	if !acked {
		return errors.New("rabbitmq did not confirm the message")
	}
	return nil
}
