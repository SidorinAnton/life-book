package messaging

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InboxTxStore описывает идемпотентные операции inbox внутри одной транзакции.
type InboxTxStore interface {
	ClaimTx(ctx context.Context, consumerGroup, eventID, eventType string) (bool, error)
	MarkProcessedTx(ctx context.Context, consumerGroup, eventID string, processedAt time.Time) error
}

// InboxCleanerStore описывает фоновую очистку обработанных записей inbox.
type InboxCleanerStore interface {
	DeleteProcessedBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

// InboxCleaner отвечает за фоновую TTL-очистку consumer_inbox вне транзакции события.
// В реальных проектах для больших таблиц вместо DELETE используют партиционирование
// по времени и DROP PARTITION, чтобы не создавать bloat и блокировки.
type InboxCleaner struct {
	pool *pgxpool.Pool
}

func NewInboxCleaner(pool *pgxpool.Pool) *InboxCleaner {
	return &InboxCleaner{pool: pool}
}

// DeleteProcessedBefore удаляет processed-записи старше cutoff.
// В продакшене обычно чистят батчами (LIMIT 1000 в цикле), чтобы не держать долгие lock'и.
func (c *InboxCleaner) DeleteProcessedBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	if c.pool == nil {
		return 0, errors.New("inbox delete processed: pool is required")
	}

	const query = `
		DELETE FROM consumer_inbox
		WHERE status = 'processed'
		  AND processed_at < $1
	`
	cmdTag, err := c.pool.Exec(ctx, query, cutoff)
	if err != nil {
		return 0, fmt.Errorf("inbox delete processed before: %w", err)
	}
	return cmdTag.RowsAffected(), nil
}

// ======

// InboxTxRepository реализует идемпотентность inbox строго внутри одной pgx.Tx.
type InboxTxRepository struct {
	tx pgx.Tx
}

func NewInboxTxRepository(tx pgx.Tx) *InboxTxRepository {
	return &InboxTxRepository{tx: tx}
}

// ClaimTx пытается занять слот (consumer_group, event_id) внутри транзакции.
// Возвращает true, если мы первые и можно выполнять бизнес-логику;
// false -- если дубль уже зафиксирован.
func (r *InboxTxRepository) ClaimTx(
	ctx context.Context,
	consumerGroup string,
	eventID string,
	eventType string,
) (bool, error) {
	if r.tx == nil {
		return false, errors.New("inbox claim: tx is required")
	}

	const query = `
		INSERT INTO consumer_inbox (consumer_group, event_id, event_type, status)
		VALUES ($1, $2, $3, 'processing')
		ON CONFLICT (consumer_group, event_id) DO NOTHING
		RETURNING consumer_group
	`
	var claimedGroup string
	err := r.tx.QueryRow(ctx, query, consumerGroup, eventID, eventType).Scan(&claimedGroup)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("inbox claim: %w", err)
	}
	return true, nil
}

// MarkProcessedTx переводит запись inbox в 'processed' и фиксирует processed_at до коммита tx.
func (r *InboxTxRepository) MarkProcessedTx(
	ctx context.Context,
	consumerGroup string,
	eventID string,
	processedAt time.Time,
) error {
	if r.tx == nil {
		return errors.New("inbox mark processed: tx is required")
	}

	const query = `
		UPDATE consumer_inbox
		SET status = 'processed',
		    processed_at = $3
		WHERE consumer_group = $1 AND event_id = $2
	`
	cmdTag, err := r.tx.Exec(ctx, query, consumerGroup, eventID, processedAt)
	if err != nil {
		return fmt.Errorf("inbox mark processed: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("inbox mark processed: record not found (group=%s event_id=%s)", consumerGroup, eventID)
	}
	return nil
}
