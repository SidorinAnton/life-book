package messaging

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
)

// RelayConfig задаёт параметры фонового опроса outbox-таблицы.
// В реальных проектах поверх этого часто добавляют метрики (batch size, lag, retry count)
// и адаптивный backoff при пустом батче, чтобы не долбить БД в холостую.
type RelayConfig struct {
	WorkerID      string
	BatchSize     int
	PollInterval  time.Duration
	RetryBaseWait time.Duration
	MaxRetryWait  time.Duration
	DefaultMaxTry int
}

// Relay читает пачки pending-записей из OutboxStore и публикует их через OutboxPublisher.
type Relay struct {
	store     OutboxStore
	publisher OutboxPublisher
	cfg       RelayConfig
	logger    *slog.Logger
}

func NewRelay(store OutboxStore, publisher OutboxPublisher, cfg RelayConfig, logger *slog.Logger) (*Relay, error) {
	if store == nil {
		return nil, errors.New("relay: store is required")
	}
	if publisher == nil {
		return nil, errors.New("relay: publisher is required")
	}
	if logger == nil {
		logger = slog.Default()
	}

	workerID := strings.TrimSpace(cfg.WorkerID)
	if workerID == "" {
		workerID = "outbox-relay"
	}
	batchSize := cfg.BatchSize
	if batchSize <= 0 {
		batchSize = 10
	}
	pollInterval := cfg.PollInterval
	if pollInterval <= 0 {
		pollInterval = 250 * time.Millisecond
	}
	retryBaseWait := cfg.RetryBaseWait
	if retryBaseWait <= 0 {
		retryBaseWait = 500 * time.Millisecond
	}
	maxRetryWait := cfg.MaxRetryWait
	if maxRetryWait <= 0 {
		maxRetryWait = 30 * time.Second
	}
	defaultMaxTry := cfg.DefaultMaxTry
	if defaultMaxTry <= 0 {
		defaultMaxTry = 10
	}

	cfg.WorkerID = workerID
	cfg.BatchSize = batchSize
	cfg.PollInterval = pollInterval
	cfg.RetryBaseWait = retryBaseWait
	cfg.MaxRetryWait = maxRetryWait
	cfg.DefaultMaxTry = defaultMaxTry

	return &Relay{
		store:     store,
		publisher: publisher,
		cfg:       cfg,
		logger:    logger,
	}, nil
}

// Run запускает цикл публикации до отмены ctx.
func (r *Relay) Run(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return nil
		}

		processedCnt, err := r.Tick(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			r.logger.Error("outbox relay tick failed",
				"worker_id", r.cfg.WorkerID,
				"error", err,
			)
			if sleepErr := sleepRelay(ctx, r.cfg.PollInterval); sleepErr != nil {
				return nil
			}
			continue
		}

		// Если пачка была неполной (или пустой), даём БД передышку до следующего опроса.
		if processedCnt < r.cfg.BatchSize {
			if sleepErr := sleepRelay(ctx, r.cfg.PollInterval); sleepErr != nil {
				return nil
			}
		}
	}
}

// Tick обрабатывает одну пачку событий. Вынесено отдельно для тестов и ручного запуска.
func (r *Relay) Tick(ctx context.Context) (int, error) {
	records, err := r.store.ClaimPending(ctx, r.cfg.BatchSize, r.cfg.WorkerID)
	if err != nil {
		return 0, err
	}
	if len(records) == 0 {
		return 0, nil
	}

	for _, rec := range records {
		if ctx.Err() != nil {
			return len(records), nil
		}

		if err := r.publisher.PublishOutbox(ctx, rec); err != nil {
			attempts := rec.Attempts + 1
			maxAttempts := rec.MaxAttempts
			if maxAttempts <= 0 {
				maxAttempts = r.cfg.DefaultMaxTry
			}

			// Исчерпаны попытки => переводим запись в failed
			if attempts >= maxAttempts {
				if markErr := r.store.MarkFailed(ctx, rec.ID, attempts, err.Error()); markErr != nil {
					r.logger.Error("outbox mark failed error",
						"id", rec.ID,
						"event_id", rec.EventID,
						"error", markErr,
					)
				}
				continue
			}

			// Вычисляем момент следующего ретрая
			nextAt := time.Now().UTC().Add(r.backoff(attempts))
			if markErr := r.store.MarkRetry(ctx, rec.ID, attempts, nextAt, err.Error()); markErr != nil {
				r.logger.Error("outbox mark retry error",
					"id", rec.ID,
					"event_id", rec.EventID,
					"error", markErr,
				)
			}
			continue
		}

		// Переводим запись в published
		if err := r.store.MarkPublished(ctx, rec.ID, time.Now().UTC()); err != nil {
			// Сообщение уже ушло в брокер, но статус в БД не обновился:
			// relay при следующем цикле может переслать дубль, поэтому консьюмер обязан быть идемпотентным.
			r.logger.Error("outbox mark published error",
				"id", rec.ID,
				"event_id", rec.EventID,
				"error", err,
			)
		}
	}

	return len(records), nil
}

// Время ожидания при ретрае (умножается на 2 при каждом следующем)
func (r *Relay) backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	wait := r.cfg.RetryBaseWait
	for i := 1; i < attempt; i++ {
		wait *= 2
		if wait >= r.cfg.MaxRetryWait {
			return r.cfg.MaxRetryWait
		}
	}
	if wait > r.cfg.MaxRetryWait {
		return r.cfg.MaxRetryWait
	}
	return wait
}

func sleepRelay(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
