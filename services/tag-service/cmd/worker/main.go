package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/observability"
	"github.com/SidorinAnton/life-book/shared/server"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

type workerApp struct {
	env        string
	log        *slog.Logger
	pool       *pgxpool.Pool
	httpAddr   string
	health     *observability.HealthHandler
	closeHooks []func(context.Context) error
}

func (a *workerApp) addCloseHook(fn func(context.Context) error) {
	a.closeHooks = append(a.closeHooks, fn)
}

func (a *workerApp) closeAll(ctx context.Context) {
	for i := len(a.closeHooks) - 1; i >= 0; i-- {
		if err := a.closeHooks[i](ctx); err != nil {
			a.log.Error("worker cleanup error", "err", err)
		}
	}
	if a.pool != nil {
		a.pool.Close()
	}
}

func bootstrapWorker(ctx context.Context, envPrefix string, defaultHTTPPort string) (*workerApp, error) {
	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "debug")
	httpPort := config.String(envPrefix+"_WORKER_HTTP_PORT", defaultHTTPPort)
	log := logger.New(env, logLevel)

	dsn := config.PostgresDSN(envPrefix)
	initCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	pool, err := db.NewPool(initCtx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	health := observability.NewHealthHandler(log)
	health.RegisterCheck("postgres", func(checkCtx context.Context) error {
		return pool.Ping(checkCtx)
	})
	// health.RegisterCheck("kafka", func(checkCtx context.Context) error {
	// 	return ...
	// })

	return &workerApp{
		env:      env,
		log:      log,
		pool:     pool,
		httpAddr: ":" + httpPort,
		health:   health,
	}, nil
}

func (a *workerApp) run(ctx context.Context, task func(ctx context.Context) error) error {
	httpSrv := &http.Server{
		Addr:         a.httpAddr,
		Handler:      a.health.Handler(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	g, runCtx := errgroup.WithContext(ctx)
	g.Go(func() error { return task(runCtx) })
	g.Go(func() error { return server.RunHTTP(runCtx, httpSrv, a.log, 5*time.Second) })

	err := g.Wait()

	cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	a.closeAll(cleanupCtx)

	return err
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	subcmd := os.Args[1]
	args := os.Args[2:]

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app, err := bootstrapWorker(ctx, "TAG_SERVICE", "8082")
	if err != nil {
		slog.Error("worker bootstrap failed", "err", err)
		os.Exit(1)
	}

	var runErr error
	switch subcmd {
	case "relay":
		runErr = runRelayCmd(ctx, app, args)
	case "consumer":
		runErr = runConsumerCmd(ctx, app, args)
	case "cleaner":
		runErr = runCleanerCmd(ctx, app, args)
	default:
		usage()
		os.Exit(2)
	}

	if runErr != nil && !errors.Is(runErr, context.Canceled) {
		app.log.Error("worker stopped with error", "subcmd", subcmd, "err", runErr)
		os.Exit(1)
	}
	app.log.Info("worker shut down gracefully", "subcmd", subcmd)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: worker <relay|consumer|cleaner> [flags]")
}
