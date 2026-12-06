package relay

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"book-review-api/internal/storage"
)

const (
	exchange       = "book-review"
	publishTimeout = 5 * time.Second
	connectTimeout = 3 * time.Second
)

// routingKeys says where each message type goes. A type missing here is a bug.
var routingKeys = map[string]string{
	"EnrichReview": "enrich-review",
}

var (
	ErrNotConfirmed = errors.New("rabbitmq did not confirm the message")
	ErrUnroutable   = errors.New("no queue accepted the message")
)

// Publisher sends outbox messages to RabbitMQ. It connects on first use and
// again after any failure, so the API can start and keep working without RabbitMQ.
type Publisher struct {
	url string

	mu      sync.Mutex
	conn    *amqp.Connection
	channel *amqp.Channel
	returns chan amqp.Return
}

func NewPublisher(url string) *Publisher {
	return &Publisher{url: url}
}

// Publish returns only once RabbitMQ has confirmed that a queue holds the message.
func (p *Publisher) Publish(ctx context.Context, m storage.OutboxMessage) error {
	key, known := routingKeys[m.Type]
	if !known {
		return fmt.Errorf("unknown message type %q", m.Type)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.connect(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()

	messageID := strconv.FormatUint(m.ID, 10)
	// Mandatory: an unroutable message comes back instead of being silently dropped.
	confirm, err := p.channel.PublishWithDeferredConfirmWithContext(ctx, exchange, key, true, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Type:         m.Type,
		MessageId:    messageID,
		Timestamp:    m.CreatedAt,
		Body:         m.Payload,
	})
	if err != nil {
		p.closeLocked()
		return err
	}
	acked, err := confirm.WaitContext(ctx)
	if err != nil {
		p.closeLocked()
		return err
	}

	// RabbitMQ sends a returned message before its confirmation, so it is already here.
	select {
	case returned := <-p.returns:
		if returned.MessageId == messageID {
			return fmt.Errorf("%w: %s (%s)", ErrUnroutable, key, returned.ReplyText)
		}
	default:
	}
	if !acked {
		return ErrNotConfirmed
	}
	return nil
}

// Ping connects if needed and reports whether RabbitMQ can be reached.
func (p *Publisher) Ping(context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.connect()
}

func (p *Publisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closeLocked()
}

func (p *Publisher) connect() error {
	if p.conn != nil && !p.conn.IsClosed() && !p.channel.IsClosed() {
		return nil
	}
	p.closeLocked()

	conn, err := amqp.DialConfig(p.url, amqp.Config{
		Dial:      amqp.DefaultDial(connectTimeout),
		Heartbeat: 10 * time.Second,
		Locale:    "en_US",
	})
	if err != nil {
		return err
	}
	channel, err := conn.Channel()
	if err == nil {
		err = channel.Confirm(false)
	}
	if err == nil {
		// RabbitMQ creates the exchange and the queues from rabbitmq/queues.json: only check they are there.
		err = channel.ExchangeDeclarePassive(exchange, amqp.ExchangeDirect, true, false, false, false, nil)
	}
	if err != nil {
		conn.Close()
		return err
	}
	p.conn, p.channel = conn, channel
	p.returns = channel.NotifyReturn(make(chan amqp.Return, 1))
	return nil
}

func (p *Publisher) closeLocked() {
	if p.conn != nil {
		p.conn.Close()
	}
	p.conn, p.channel, p.returns = nil, nil, nil
}
