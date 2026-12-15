package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/services/gateway/internal/handler"
	"github.com/SidorinAnton/life-book/services/gateway/internal/middleware"
	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/grpcx"
	"github.com/SidorinAnton/life-book/shared/httpx"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/server"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// @title           Life Book Gateway API
// @version         1.0
// @description     Публичный HTTP/REST API шлюза (BFF) для приложения Life Book.
// @BasePath        /api/v1
// @schemes         http https
func main() {
	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "debug")
	httpAddr := config.String("GATEWAY_HTTP_ADDR", ":8080")
	userSvcGrpcAddr := config.String("USER_SERVICE_GRPC_ADDR", "localhost:50051")

	log := logger.New(env, logLevel)

	accessSecret, err := config.MustString("JWT_ACCESS_SECRET")
	if err != nil {
		log.Error("server stopped with error", "err", err)
		os.Exit(1)
	}

	// 1. gRPC-соединение
	//    Одно на всё приложение — gRPC держит пул HTTP/2-стримов поверх TCP.
	//    В реальности: insecure только для локальной разработки; в проде — TLS/mTLS,
	//    а в K8s — ещё и с балансировкой (grpc.WithDefaultServiceConfig + round_robin).
	//
	// User-Service
	connUserSvc, err := grpc.NewClient(
		userSvcGrpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(grpcx.UnaryClientMetadata()),
	)
	if err != nil {
		log.Error("failed to dial user-service", "addr", userSvcGrpcAddr, "err", err)
		os.Exit(1)
	}
	defer connUserSvc.Close()

	// 2. Клиенты и Хендлеры
	// User-Service
	userSvcAuthClient := pb.NewAuthServiceClient(connUserSvc)
	userSvcProfileClient := pb.NewProfileServiceClient(connUserSvc)
	userSvcSettingsClient := pb.NewSettingsServiceClient(connUserSvc)

	authHandler := handler.NewAuthHandler(userSvcAuthClient, log)
	profileHandler := handler.NewProfileHandler(userSvcProfileClient, log)
	settingsHandler := handler.NewSettingsHandler(userSvcSettingsClient, log)

	// 3. Маршруты
	// Для healthz, readyz, metrics
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		// PING services (may be GET /readyz)
		// PING redis for rate limit
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Публичные auth-эндпоинты
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", authHandler.Logout)

	// Защищённые эндпоинты — JWT-middleware.
	protected := http.NewServeMux()
	protected.HandleFunc("GET /api/v1/users/me", profileHandler.Get)
	protected.HandleFunc("PATCH /api/v1/users/me", profileHandler.PatchUpdate)
	protected.HandleFunc("GET /api/v1/users/me/settings", settingsHandler.Get)
	protected.HandleFunc("PATCH /api/v1/users/me/settings", settingsHandler.PatchUpdate)

	mux.Handle("/api/v1/users/", middleware.JWTAuth(accessSecret)(protected))

	// 4. Общая обвязка: RequestID снаружи (чтобы логгер и JWT видели request_id),
	//    потом Logging, потом Recovery (чтобы паника в хендлере не роняла процесс).
	httpHandler := httpx.RequestID(httpx.Logging(log)(httpx.Recovery(log)(mux)))
	httpSrv := &http.Server{
		Addr:              httpAddr,
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// 5. Запуск
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := server.RunHTTP(ctx, httpSrv, log, 5*time.Second); err != nil && !errors.Is(err, context.Canceled) {
		log.Error("gateway stopped with error", "err", err)
		os.Exit(1)
	}
	log.Info("gateway shut down gracefully")
}
