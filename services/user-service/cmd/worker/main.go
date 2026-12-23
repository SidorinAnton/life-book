package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/kafka"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/SidorinAnton/life-book/shared/observability"
	"github.com/SidorinAnton/life-book/shared/server"
	"golang.org/x/sync/errgroup"
)

func main() {
	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "debug")
	workerHTTPPort := config.String("USER_SERVICE_WORKER_HTTP_PORT", "8081")
	log := logger.New(env, logLevel)

	// 1. Пул Postgres (тот же DSN, что у api -- общая БД user_db)
	dsn := config.PostgresDSN("USER_SERVICE")
	initCtx, initCancel := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := db.NewPool(initCtx, dsn)
	initCancel()
	if err != nil {
		log.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	// 2. Kafka config + producer
	kafkaCfg, err := kafka.LoadConfig("USER_SERVICE")
	if err != nil {
		log.Error("failed to load kafka config", "err", err)
		os.Exit(1)
	}
	producer, err := kafka.NewProducer(kafkaCfg, log)
	if err != nil {
		log.Error("failed to create kafka producer", "err", err)
		os.Exit(1)
	}
	defer func() {
		if err := producer.Close(); err != nil {
			log.Error("failed to close kafka producer", "err", err)
		}
	}()

	// 3. Outbox publisher (адаптер Producer --> messaging.OutboxPublisher)
	publisher, err := kafka.NewOutboxPublisher(producer)
	if err != nil {
		log.Error("failed to create outbox publisher", "err", err)
		os.Exit(1)
	}

	// 4. Outbox repository + relay
	// WorkerID: в реальности -- hostname + pid (или pod name в k8s), чтобы
	// различать воркеры в логах. Здесь -- "user-outbox-1" (один воркер в compose).
	// При масштабировании (N реплик) -- hostname.
	outboxRepo := repository.NewOutboxRepository(pool, 0)

	workerID := config.String("HOSTNAME", "user-outbox-1")
	batchSize, err := config.Int("OUTBOX_BATCH_SIZE", 10)
	if err != nil {
		log.Error("failed to read OUTBOX_BATCH_SIZE", "err", err)
		os.Exit(1)
	}
	defaultMaxTry, err := config.Int("OUTBOX_DEFAULT_MAX_TRY", 10)
	if err != nil {
		log.Error("failed to read OUTBOX_DEFAULT_MAX_TRY", "err", err)
		os.Exit(1)
	}

	relay, err := messaging.NewRelay(
		outboxRepo,
		publisher,
		messaging.RelayConfig{
			WorkerID:      workerID,
			BatchSize:     batchSize,
			PollInterval:  config.Duration("OUTBOX_POLL_INTERVAL", 250*time.Millisecond),
			RetryBaseWait: config.Duration("OUTBOX_RETRY_BASE_WAIT", 500*time.Millisecond),
			MaxRetryWait:  config.Duration("OUTBOX_RETRY_MAX_WAIT", 30*time.Second),
			DefaultMaxTry: defaultMaxTry,
		},
		log,
	)
	if err != nil {
		log.Error("failed to create outbox relay", "err", err)
		os.Exit(1)
	}

	// 5. Cleaner
	cleanerInterval := config.Duration("OUTBOX_CLEANER_INTERVAL", time.Hour)
	cleanerRetention := config.Duration("OUTBOX_CLEANER_RETENTION", 7*24*time.Hour)

	// 6. HTTP-сервер для health/ready/metrics
	healthHandler := observability.NewHealthHandler(log)
	healthHandler.RegisterCheck("postgres", func(ctx context.Context) error {
		return pool.Ping(ctx)
	})
	// healthHandler.RegisterCheck("kafka", func(ctx context.Context) error {
	//     kafka.Client.Metadata(ctx, &kafka.MetadataRequest{Topics: []string{"user.registered"}})
	//     ...
	// })

	httpMux := healthHandler.Handler()
	httpSrv := &http.Server{
		Addr:         ":" + workerHTTPPort,
		Handler:      httpMux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 7. Запуск через errgroup + graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return server.RunHTTP(ctx, httpSrv, log, 5*time.Second) })
	g.Go(func() error { return relay.Run(ctx) })
	g.Go(func() error { return runOutboxCleaner(ctx, outboxRepo, log, cleanerInterval, cleanerRetention) })

	if err := g.Wait(); err != nil {
		log.Error("worker stopped with error", "err", err)
		os.Exit(1)
	}
	log.Info("worker shut down gracefully")
}
