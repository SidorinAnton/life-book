package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/services/user-service/internal/handler/grpchandler"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/grpcx"
	"github.com/SidorinAnton/life-book/shared/httpx"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/postgres"
	"github.com/SidorinAnton/life-book/shared/server"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
)

func main() {
	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "debug")
	httpPort := config.String("USER_SERVICE_HTTP_PORT", "8081")
	grpcPort := config.String("USER_SERVICE_GRPC_PORT", "50051")

	log := logger.New(env, logLevel)

	jwtAccessSecret, err := config.MustString("JWT_ACCESS_SECRET")
	if err != nil {
		log.Error("server stopped with error", "err", err)
		os.Exit(1)
	}

	// 1. Пул Postgres
	dsn := config.PostgresDSN("USER_SERVICE")
	initCtx, initCancel := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := postgres.NewPool(initCtx, dsn)
	initCancel()
	if err != nil {
		log.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	// 2. Репозитории
	userRepo := repository.NewUserRepository(pool)
	tokenRepo := repository.NewRefreshTokenRepository(pool)
	regRepo := repository.NewUserRegistrationRepository(pool)
	profileRepo := repository.NewProfileRepository(pool)
	settingsRepo := repository.NewSettingsRepository(pool)

	// 3. Сервис
	authSvc := service.NewAuthService(userRepo, tokenRepo, regRepo, service.AuthConfig{
		AccessSecret:  jwtAccessSecret,
		RefreshSecret: config.String("JWT_REFRESH_SECRET", ""),
		AccessTTL:     config.Duration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTTL:    config.Duration("JWT_REFRESH_TTL", 168*time.Hour),
		BcryptCost:    0, // defaultCost
	})
	profileSvc := service.NewProfileService(profileRepo, userRepo)
	settingsSvc := service.NewSettingsService(settingsRepo, userRepo)

	// 4. gRPC-сервер с перехватчиками
	grpcSrv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcx.UnaryServerRecovery(log),
			grpcx.UnaryServerMetadata(), // поднимет x-request-id/x-user-id из metadata в ctx
			grpcx.UnaryServerRequireUserIDExcept(
				pb.AuthService_Register_FullMethodName,
				pb.AuthService_Login_FullMethodName,
				pb.AuthService_Refresh_FullMethodName,
				pb.AuthService_Logout_FullMethodName,
			),
			grpcx.UnaryServerLogging(log),
		),
	)

	pb.RegisterAuthServiceServer(grpcSrv, grpchandler.NewAuthServer(authSvc, log))
	pb.RegisterProfileServiceServer(grpcSrv, grpchandler.NewProfileServer(profileSvc, log))
	pb.RegisterSettingsServiceServer(grpcSrv, grpchandler.NewSettingsServer(settingsSvc, log))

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
	// mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
	//
	// })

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
