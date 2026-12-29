package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/kafka"
	"github.com/SidorinAnton/life-book/shared/messaging"
)

func runRelayCmd(ctx context.Context, app *workerApp, args []string) error {
	batchSizeVal, _ := config.Int("OUTBOX_BATCH_SIZE", 100)
	defaultMaxTryVal, _ := config.Int("OUTBOX_DEFAULT_MAX_TRY", 10)

	fs := flag.NewFlagSet("relay", flag.ContinueOnError)
	workerID := fs.String("worker-id", config.String("OUTBOX_WORKER_ID", defaultWorkerID()), "unique outbox worker id")
	batchSize := fs.Int("batch-size", batchSizeVal, "max records claimed per tick")
	pollInterval := fs.Duration("poll-interval", config.Duration("OUTBOX_POLL_INTERVAL", 250*time.Millisecond), "delay between ticks")
	retryBaseWait := fs.Duration("retry-base-wait", config.Duration("OUTBOX_RETRY_BASE_WAIT", 500*time.Millisecond), "delay ...")
	maxRetryWait := fs.Duration("max-retry-wait", config.Duration("OUTBOX_RETRY_MAX_WAIT", 30*time.Second), "delay ...")
	defaultMaxTry := fs.Int("default-max-try", defaultMaxTryVal, "...")
	leaseTTL := fs.Duration("lease-ttl", config.Duration("OUTBOX_LEASE_TTL", 30*time.Second), "outbox processing lease duration")
	if err := fs.Parse(args); err != nil {
		return err
	}

	kafkaCfg, err := kafka.LoadConfig("USER_SERVICE")
	if err != nil {
		return fmt.Errorf("load kafka config: %w", err)
	}
	producer, err := kafka.NewProducer(kafkaCfg, app.log)
	if err != nil {
		return fmt.Errorf("create kafka producer: %w", err)
	}
	app.addCloseHook(func(context.Context) error {
		return producer.Close()
	})

	publisher, err := kafka.NewOutboxPublisher(producer)
	if err != nil {
		app.log.Error("failed to create outbox publisher", "err", err)
		return err
	}

	outboxRepo := messaging.NewOutboxRelayRepository(app.pool, *leaseTTL)

	relayCfg := messaging.RelayConfig{
		WorkerID:      *workerID,
		BatchSize:     *batchSize,
		PollInterval:  *pollInterval,
		RetryBaseWait: *retryBaseWait,
		MaxRetryWait:  *maxRetryWait,
		DefaultMaxTry: *defaultMaxTry,
	}
	relay, err := messaging.NewRelay(outboxRepo, publisher, relayCfg, app.log)
	if err != nil {
		app.log.Error("failed to create outbox relay", "err", err)
		os.Exit(1)
	}

	app.log.Info("starting outbox relay worker",
		"worker_id", *workerID,
		"batch_size", *batchSize,
		"poll_interval", pollInterval.String(),
		"lease_ttl", leaseTTL.String(),
	)

	return app.run(ctx, relay.Run)
}

func defaultWorkerID() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return "user-relay"
	}
	return "user-relay-" + host
}
