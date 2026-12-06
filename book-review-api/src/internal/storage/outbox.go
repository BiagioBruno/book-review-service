package storage

import (
	"context"
	"database/sql"
	"time"
)

type OutboxMessage struct {
	ID        uint64
	Type      string
	Payload   []byte
	CreatedAt time.Time
}

// PublishPending locks up to limit messages, passes them to publish in order,
// and deletes those it accepted: once RabbitMQ holds a message, the row is no
// longer needed. It stops at the first failure: the remaining messages are
// tried again on the next call.
// SKIP LOCKED lets several relays work side by side without taking the same rows.
func (s *Store) PublishPending(ctx context.Context, limit int, publish func(context.Context, OutboxMessage) error) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, wrap(err)
	}
	defer tx.Rollback()

	pending, err := lockPending(ctx, tx, limit)
	if err != nil {
		return 0, err
	}

	published := 0
	var publishErr error
	for _, m := range pending {
		if publishErr = publish(ctx, m); publishErr != nil {
			break
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM outbox_messages WHERE id = ?`, m.ID); err != nil {
			return 0, wrap(err)
		}
		published++
	}
	if err := tx.Commit(); err != nil {
		return 0, wrap(err)
	}
	return published, publishErr
}

func lockPending(ctx context.Context, tx *sql.Tx, limit int) ([]OutboxMessage, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, message_type, payload, created_at FROM outbox_messages
		ORDER BY id
		LIMIT ?
		FOR UPDATE SKIP LOCKED`, limit)
	if err != nil {
		return nil, wrap(err)
	}
	defer rows.Close()

	var pending []OutboxMessage
	for rows.Next() {
		var m OutboxMessage
		if err := rows.Scan(&m.ID, &m.Type, &m.Payload, &m.CreatedAt); err != nil {
			return nil, wrap(err)
		}
		pending = append(pending, m)
	}
	return pending, wrap(rows.Err())
}
