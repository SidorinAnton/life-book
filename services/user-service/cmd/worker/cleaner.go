package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
)

// runOutboxCleaner периодически удаляет published-записи outbox старше retention.
//   - Cleaner часто выносят в отдельный k8s CronJob (не в воркер), чтобы
//     не смешивать с relay. Или в отдельный бинарь cmd/cleaner.
//   - Удаляют батчами (LIMIT 1000 в цикле), чтобы не держать долгую блокировку.
//   - Или партиционируют таблицу по created_at и делают DROP PARTITION.
//   - Метрика outbox_cleaner_deleted_total — в Prometheus.
func runOutboxCleaner(
	ctx context.Context,
	repo *repository.OutboxRepository,
	logger *slog.Logger,
	interval time.Duration,
	retention time.Duration,
) error {
	if interval <= 0 {
		interval = time.Hour
	}
	if retention <= 0 {
		retention = 7 * 24 * time.Hour
	}

	logger.Info("outbox cleaner started",
		"interval", interval.String(),
		"retention", retention.String(),
	)

	// Первый запуск сразу (не ждём interval), чтобы не копить мусор при старте после долгого простоя
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	runOnce := func() {
		cutoff := time.Now().UTC().Add(-retention)
		deleted, err := repo.DeletePublishedBefore(ctx, cutoff)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Error("outbox cleaner delete failed", "error", err)
			return
		}
		if deleted > 0 {
			logger.Info("outbox cleaner deleted published rows",
				"deleted", deleted,
				"cutoff", cutoff.Format(time.RFC3339),
			)
		}
	}

	runOnce() // сразу при старте

	for {
		select {
		case <-ctx.Done():
			logger.Info("outbox cleaner stopped")
			return nil
		case <-ticker.C:
			runOnce()
		}
	}
}
