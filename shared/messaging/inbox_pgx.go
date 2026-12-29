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

// DeleteProcessedBeforeBatch удаляет processed-записи старше cutoff батчами.
// В продакшене для больших таблиц вместо DELETE используют партиционирование
// по времени и DROP PARTITION, чтобы не создавать bloat и блокировки.
func (c *InboxCleaner) DeleteProcessedBefore(
	ctx context.Context,
	cutoff time.Time,
	batchSize int, // Размер одной пачки DELETE (по умолчанию 1000).
	maxBatches int, // Максимум пачек за один вызов (0 -- без лимита).
	pause time.Duration, // Пауза между пачками, чтобы снизить давление на I/O и WAL.
) (int64, error) {
	if c.pool == nil {
		return 0, errors.New("inbox delete processed: pool is required")
	}

	if batchSize <= 0 {
		batchSize = 1000
	}

	const query = `
		WITH batch AS (
			SELECT consumer_group, event_id
			FROM consumer_inbox
			WHERE status = 'processed'
			  AND processed_at IS NOT NULL
			  AND processed_at < $1
			ORDER BY processed_at, consumer_group, event_id
			LIMIT $2
		)
		
		DELETE FROM consumer_inbox ci
		USING batch
		WHERE ci.consumer_group = batch.consumer_group
		  AND ci.event_id = batch.event_id
	`

	var totalDeleted int64
	for batchNum := 0; ; batchNum++ {
		if err := ctx.Err(); err != nil {
			return totalDeleted, fmt.Errorf("inbox delete processed batch: %w", err)
		}
		if maxBatches > 0 && batchNum >= maxBatches {
			break
		}

		cmdTag, err := c.pool.Exec(ctx, query, cutoff, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("inbox delete processed before: %w", err)
		}

		deleted := cmdTag.RowsAffected()
		totalDeleted += deleted

		// Если удалили меньше лимита -- старых записей больше нет.
		if deleted < int64(batchSize) {
			break
		}

		if pause > 0 {
			timer := time.NewTimer(pause)
			select {
			case <-ctx.Done():
				timer.Stop()
				return totalDeleted, fmt.Errorf("inbox delete processed batch: %w", ctx.Err())
			case <-timer.C:
			}
		}
	}

	return totalDeleted, nil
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
