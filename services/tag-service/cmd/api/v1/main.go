package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/SidorinAnton/life-book/proto/tag/v1"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/handler"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/repository"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/grpcx"
	"github.com/SidorinAnton/life-book/shared/httpx"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/server"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

func main() {
	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "debug")
	httpPort := config.String("TAG_SERVICE_HTTP_PORT", "8082")
	grpcPort := config.String("TAG_SERVICE_GRPC_PORT", "50052")

	log := logger.New(env, logLevel)

	// 1. Пул Postgres
	dsn := config.PostgresDSN("TAG_SERVICE")
	initCtx, initCancel := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := db.NewPool(initCtx, dsn)
	initCancel()
	if err != nil {
		log.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	// 2. Репозитории
	tagRepo := repository.NewTagRepository(pool)
	entityTagRepo := repository.NewEntityTagRepository(pool)

	// 3. Сервисы
	tagSvc := service.NewTagService(tagRepo)
	entityTagSvc := service.NewEntityTagService(entityTagRepo, tagRepo)

	// 4. gRPC-сервер с перехватчиками
	// Для TagService и EntityTagService все методы требуют x-user-id в metadata, поэтому исключений (как у auth) здесь нет.
	grpcSrv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcx.UnaryServerRecovery(log),
			grpcx.UnaryServerMetadata(),
			grpcx.UnaryServerRequireUserIDAll(),
			grpcx.UnaryServerLogging(log),
		),
	)

	pb.RegisterTagServiceServer(grpcSrv, handler.NewTagServer(tagSvc, log))
	pb.RegisterEntityTagServiceServer(grpcSrv, handler.NewEntityTagServer(entityTagSvc, log))

	// 5. HTTP-сервер для healthz, readyz, metrics
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			log.WarnContext(r.Context(), "readiness check failed", "err", err)
			http.Error(w, "postgres unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	})

	httpSrv := &http.Server{
		Addr:         ":" + httpPort,
		Handler:      httpx.RequestID(httpx.Logging(log)(mux)),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 6. Запуск
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return server.RunHTTP(ctx, httpSrv, log, 5*time.Second) })
	g.Go(func() error { return server.RunGRPC(ctx, grpcSrv, ":"+grpcPort, log, 5*time.Second) })
	if err := g.Wait(); err != nil {
		log.Error("server stopped with error", "err", err)
		os.Exit(1)
	}
	log.Info("servers shut down gracefully")
}
