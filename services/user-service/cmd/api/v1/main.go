package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/handler"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/middleware"
	"github.com/SidorinAnton/life-book/shared/postgres"
	"github.com/SidorinAnton/life-book/shared/server"
)

func main() {
	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "debug")
	port := config.String("USER_SERVICE_HTTP_PORT", "8081")

	log := logger.New(env, logLevel)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// ======================= Auth
	dsn := buildDSN()
	initCtx, initCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer initCancel()

	pool, err := postgres.NewPool(initCtx, dsn)
	if err != nil {
		log.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	userStore := repository.NewUserRepository(pool)
	tokenStore := repository.NewRefreshTokenRepository(pool)
	registrationStore := repository.NewUserRegistrationRepository(pool)

	cfg := service.AuthConfig{
		AccessSecret:  config.String("JWT_ACCESS_SECRET", "change_me_in_local_env"),
		RefreshSecret: config.String("JWT_REFRESH_SECRET", "change_me_in_local_env"),
		AccessTTL:     config.Duration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTTL:    config.Duration("JWT_REFRESH_TTL", 7*24*time.Hour),
	}
	authService := service.NewAuthService(userStore, tokenStore, registrationStore, cfg)
	authHandler := handler.NewAuthHandler(authService, log)

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", authHandler.Logout)

	httpHandler := middleware.RequestID(middleware.Logging(log)(mux))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      httpHandler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := server.RunHTTP(ctx, srv, log, 5*time.Second); err != nil {
		log.Error("user-service failed", "err", err)
		os.Exit(1)
	}
}

func buildDSN() string {
	if v := config.String("DATABASE_URL", ""); v != "" {
		return v
	}

	host := config.String("USER_SERVICE_DB_HOST", "localhost")
	port := config.String("USER_SERVICE_DB_PORT", "5432")
	name := config.String("USER_SERVICE_DB_NAME", "lifebook_users")
	user := config.String("USER_SERVICE_DB_USER", "lifebook")
	pass := config.String("USER_SERVICE_DB_PASSWORD", "change_me_in_local_env")
	sslmode := config.String("USER_SERVICE_DB_SSLMODE", "disable")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, pass, host, port, name, sslmode)
}
