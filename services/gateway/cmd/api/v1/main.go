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
	sharedredis "github.com/SidorinAnton/life-book/shared/redis"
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

	redisAddr := config.String("GATEWAY_REDIS_ADDR", "localhost:6379")
	redisPassword := config.String("GATEWAY_REDIS_PASSWORD", "")
	redisDB, err := config.Int("GATEWAY_REDIS_DB", 0)

	log := logger.New(env, logLevel)
	if err != nil {
		log.Error("invalid redis db config", "err", err)
		os.Exit(1)
	}

	rateLimitRPS, err := config.Int("RATE_LIMIT_RPS", 20)
	if err != nil {
		log.Error("invalid rate limit rps config", "err", err)
		os.Exit(1)
	}

	accessSecret, err := config.MustString("JWT_ACCESS_SECRET")
	if err != nil {
		log.Error("server stopped with error", "err", err)
		os.Exit(1)
	}

	// Контекст жизненного цикла приложения — нужен для стартовых проверок и graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 1. Подключения к инфраструктуре (gRPC и Redis)
	//    В реальности: insecure только для локальной разработки; в проде — TLS/mTLS,
	//    а в K8s — ещё и с балансировкой (grpc.WithDefaultServiceConfig + round_robin).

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

	redisClient, err := sharedredis.NewClient(ctx, sharedredis.RedisConfig{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})
	if err != nil {
		log.Error("failed to connect to redis", "addr", redisAddr, "err", err)
		os.Exit(1)
	}
	defer func() {
		if closeErr := redisClient.Close(); closeErr != nil {
			log.Warn("failed to close redis client", "err", closeErr)
		}
	}()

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
		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := redisClient.Ping(pingCtx).Err(); err != nil {
			log.WarnContext(r.Context(), "readiness check failed: redis ping error", "err", err)
			httpx.WriteError(w, r, http.StatusServiceUnavailable, "not_ready", "redis is unavailable")
			return
		}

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

	// 4. Общая обвязка:
	//    RequestID -> Logging -> Recovery,
	//    затем IPRateLimit по IP до JWT и бизнес-хендлеров.
	rateLimitedMux := middleware.IPRateLimit(redisClient, log, middleware.RateLimitConfig{
		Limit:  rateLimitRPS,
		Window: time.Second,
		Prefix: "rl:ip",
	})(mux)

	httpHandler := httpx.RequestID(httpx.Logging(log)(httpx.Recovery(log)(rateLimitedMux)))
	httpSrv := &http.Server{
		Addr:              httpAddr,
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// 5. Запуск
	if err := server.RunHTTP(ctx, httpSrv, log, 5*time.Second); err != nil && !errors.Is(err, context.Canceled) {
		log.Error("gateway stopped with error", "err", err)
		os.Exit(1)
	}
	log.Info("gateway shut down gracefully")
}
