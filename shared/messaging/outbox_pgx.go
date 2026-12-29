package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OutboxCleanerStore описывает фоновую очистку опубликованных записей outbox.
type OutboxCleanerStore interface {
	DeletePublishedBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

// OutboxTxStore описывает постановку события в outbox внутри транзакции домена.
type OutboxTxStore interface {
	Enqueue(ctx context.Context, rec OutboxRecord) error
}

// OutboxCleaner отвечает за TTL-очистку published-записей вне транзакции события.
type OutboxCleaner struct {
	pool *pgxpool.Pool
}

func NewOutboxCleaner(pool *pgxpool.Pool) *OutboxCleaner {
	return &OutboxCleaner{pool: pool}
}

// DeletePublishedBefore удаляет published-записи старше cutoff батчами.
//
// В реальности:
//   - Удаляют батчами (LIMIT 1000 в подзапросе), чтобы не держать долгую блокировку на большой таблице
//   - Или партиционируют таблицу по created_at (RANGE partition) и делают DROP PARTITION -- мгновенно, без блокировок
//   - failed-записи НЕ удаляют (нужен ручной разбор) -- или архивируют в отдельную таблицу outbox_failed для аудита
func (c *OutboxCleaner) DeletePublishedBefore(ctx context.Context,
	cutoff time.Time,
	batchSize int, // Размер одной пачки DELETE (по умолчанию 1000).
	maxBatches int, // Максимум пачек за один вызов (0 -- без лимита).
	pause time.Duration, // Пауза между пачками, чтобы снизить давление на I/O и WAL.
) (int64, error) {
	if c.pool == nil {
		return 0, errors.New("outbox delete published: pool is required")
	}

	if batchSize <= 0 {
		batchSize = 1000
	}

	const query = `
		WITH batch AS (
			SELECT id
			FROM outbox
			WHERE status = 'published'
			  AND published_at IS NOT NULL
			  AND published_at < $1
			ORDER BY published_at, id
			LIMIT $2
		)
		
		DELETE FROM outbox o
		USING batch
		WHERE o.id = batch.id
	`

	var totalDeleted int64
	for batchNum := 0; ; batchNum++ {
		if err := ctx.Err(); err != nil {
			return totalDeleted, fmt.Errorf("outbox delete published batch: %w", err)
		}
		if maxBatches > 0 && batchNum >= maxBatches {
			break
		}

		cmdTag, err := c.pool.Exec(ctx, query, cutoff, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("outbox delete published before: %w", err)
		}

		deleted := cmdTag.RowsAffected()
		totalDeleted += deleted

		// Если удалили меньше лимита -- старых published-записей больше нет.
		if deleted < int64(batchSize) {
			break
		}

		if pause > 0 {
			timer := time.NewTimer(pause)
			select {
			case <-ctx.Done():
				timer.Stop()
				return totalDeleted, fmt.Errorf("outbox delete published batch: %w", ctx.Err())
			case <-timer.C:
			}
		}
	}

	return totalDeleted, nil
}

// ===============

// OutboxTxRepository пишет записи в outbox строго внутри pgx.Tx.
type OutboxTxRepository struct {
	tx pgx.Tx
}

func NewOutboxTxRepository(tx pgx.Tx) *OutboxTxRepository {
	return &OutboxTxRepository{tx: tx}
}

// Enqueue пишет событие в outbox ВНУТРИ транзакции.
func (r *OutboxTxRepository) Enqueue(ctx context.Context, rec OutboxRecord) error {
	if r.tx == nil {
		return errors.New("outbox enqueue: tx is required")
	}
	if rec.EventID == "" {
		return errors.New("outbox enqueue: event_id is required")
	}
	if rec.EventType == "" {
		return errors.New("outbox enqueue: event_type is required")
	}
	if rec.Topic == "" {
		return errors.New("outbox enqueue: topic is required")
	}
	if rec.PartitionKey == "" {
		return errors.New("outbox enqueue: partition_key is required")
	}
	if len(rec.Payload) == 0 {
		return errors.New("outbox enqueue: payload is required")
	}

	headersJSON, err := rec.HeadersJSON()
	if err != nil {
		return fmt.Errorf("outbox enqueue: marshal headers: %w", err)
	}

	var maxAttempts *int
	if rec.MaxAttempts > 0 {
		v := rec.MaxAttempts
		maxAttempts = &v
	}

	const query = `
		INSERT INTO outbox (event_id, event_type, topic, partition_key, payload, headers, max_attempts)
		VALUES ($1, $2, $3, $4, $5, $6, COALESCE($7, 10))
	`
	_, err = r.tx.Exec(ctx, query,
		rec.EventID,
		rec.EventType,
		rec.Topic,
		rec.PartitionKey,
		rec.Payload,
		headersJSON,
		maxAttempts,
	)
	if err != nil {
		return fmt.Errorf("outbox enqueue: insert: %w", err)
	}
	return nil
}

// ===============

// defaultOutboxLeaseTTL -- сколько запись "занята" воркером в статусе processing.
// Если воркер упал, не успев пометить published/failed, запись "зависает" в
// processing. По истечении lease другой воркер может её перехватить (см. ClaimPending).
//
// В реальности lease часто делают через heartbeat: воркер продлевает locked_until
// каждые N секунд, пока работает.
const defaultOutboxLeaseTTL = 30 * time.Second

// Метрики (outbox_lag_seconds, outbox_pending_count, outbox_publish_errors_total)
// 	вешают на каждый метод -- чтобы видеть, что relay не отстаёт.

// OutboxRelayRepository реализует OutboxStore поверх *pgxpool.Pool для Relay.
type OutboxRelayRepository struct {
	pool     *pgxpool.Pool
	leaseTTL time.Duration
}

var _ OutboxStore = (*OutboxRelayRepository)(nil)

func NewOutboxRelayRepository(pool *pgxpool.Pool, leaseTTL time.Duration) *OutboxRelayRepository {
	if leaseTTL <= 0 {
		leaseTTL = defaultOutboxLeaseTTL
	}
	return &OutboxRelayRepository{pool: pool, leaseTTL: leaseTTL}
}

// ClaimPending забирает пачку pending-записей (или зависших processing с истёкшим lease) и помечает их processing.
//
// SQL:
//   - CTE claimed: SELECT ... FOR UPDATE SKIP LOCKED -- блокирует выбранные
//     строки от других воркеров, но НЕ ждёт их (SKIP LOCKED). Это позволяет
//     N воркерам параллельно разбирать outbox без конфликтов.
//     Либо делают через advisory locks / queue-таблицы (pgmq, River, watermill).
//   - Основной UPDATE: ставит status='processing', worker_id, locked_until.
//   - RETURNING: возвращает обновлённые строки -- их relay опубликует.
//   - Иногда добавляют ORDER BY created_at
func (r *OutboxRelayRepository) ClaimPending(ctx context.Context, batchSize int, workerID string) ([]OutboxRecord, error) {
	if r.pool == nil {
		return nil, errors.New("outbox claim: pool is required")
	}

	if batchSize <= 0 {
		batchSize = 10
	}
	if workerID == "" {
		workerID = "outbox-relay"
	}

	leaseUntil := time.Now().UTC().Add(r.leaseTTL)

	const query = `
		WITH claimed AS (
			SELECT o.id
			FROM outbox o
			WHERE o.status = 'pending'
			AND o.next_attempt_at <= NOW()
			AND (o.locked_until IS NULL OR o.locked_until < NOW())
			AND o.attempts < o.max_attempts
			ORDER BY o.created_at ASC
			FOR UPDATE SKIP LOCKED
			LIMIT $1
		)
		
		UPDATE outbox o
		SET status = 'processing',
			worker_id = $2,
			locked_until = $3,
			attempts = o.attempts + 1
		FROM claimed
		WHERE o.id = claimed.id
		RETURNING
			o.id,
			o.event_id,
			o.event_type,
			o.topic,
			o.partition_key,
			o.payload,
			o.headers,
			o.status,
			o.attempts,
			o.max_attempts,
			o.next_attempt_at,
			o.last_error,
			o.worker_id,
			o.locked_until,
			o.created_at,
			o.published_at;
	`

	rows, err := r.pool.Query(ctx, query, batchSize, workerID, leaseUntil)
	if err != nil {
		return nil, fmt.Errorf("outbox claim pending: %w", err)
	}
	defer rows.Close()

	records := make([]OutboxRecord, 0, batchSize)
	for rows.Next() {
		rec, err := scanOutboxRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("outbox claim pending: scan: %w", err)
		}
		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("outbox claim pending: iterate: %w", err)
	}
	return records, nil
}

// MarkPublished помечает запись как успешно опубликованную.
func (r *OutboxRelayRepository) MarkPublished(ctx context.Context, id string, publishedAt time.Time) error {
	const query = `
		UPDATE outbox
		SET status = 'published',
		    published_at = $2,
		    locked_until = NULL,
		    last_error = NULL
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, id, publishedAt)
	return err
}

// MarkRetry помечает запись на повторную попытку с backoff.
// nextAttemptAt вычисляет Relay (через backoff(attempts)) и передаёт сюда --
// репозиторий не знает про политику backoff.
func (r *OutboxRelayRepository) MarkRetry(ctx context.Context, id string, attempts int, nextAttemptAt time.Time, lastErr string) error {
	const query = `
		UPDATE outbox
		SET status = 'pending',
		    attempts = $2,
		    next_attempt_at = $3,
		    last_error = $4,
		    locked_until = NULL,
		    worker_id = NULL
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, id, attempts, nextAttemptAt, lastErr)
	return err
}

// MarkFailed помечает запись как окончательно проваленную (исчерпаны попытки).
// Aлерт в Prometheus (outbox_failed_count > 0) + дашборд в Grafana + ручной retry через админку.
func (r *OutboxRelayRepository) MarkFailed(ctx context.Context, id string, attempts int, lastErr string) error {
	const query = `
		UPDATE outbox
		SET status = 'failed',
		    attempts = $2,
		    last_error = $3,
		    locked_until = NULL,
		    worker_id = NULL
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, id, attempts, lastErr)
	return err
}

func scanOutboxRecord(row pgx.Row) (OutboxRecord, error) {
	var (
		rec           OutboxRecord
		headersJSON   []byte
		lastError     *string
		workerID      *string
		lockedUntil   *time.Time
		publishedAt   *time.Time
		nextAttemptAt time.Time
		createdAt     time.Time
		status        string
	)

	err := row.Scan(
		&rec.ID,
		&rec.EventID,
		&rec.EventType,
		&rec.Topic,
		&rec.PartitionKey,
		&rec.Payload,
		&headersJSON,
		&status,
		&rec.Attempts,
		&rec.MaxAttempts,
		&nextAttemptAt,
		&lastError,
		&workerID,
		&lockedUntil,
		&createdAt,
		&publishedAt,
	)
	if err != nil {
		return rec, err
	}

	rec.Status = OutboxStatus(status)
	rec.NextAttemptAt = nextAttemptAt
	rec.CreatedAt = createdAt

	if lastError != nil {
		rec.LastError = *lastError
	}
	if publishedAt != nil {
		rec.PublishedAt = publishedAt
	}
	if len(headersJSON) > 0 {
		headers := map[string]string{}
		if err := json.Unmarshal(headersJSON, &headers); err != nil {
			return rec, fmt.Errorf("unmarshal outbox headers: %w", err)
		}
		rec.Headers = headers
	}
	return rec, nil
}
