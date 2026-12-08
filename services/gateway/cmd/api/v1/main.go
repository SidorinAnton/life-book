package main

import (
	"context"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SidorinAnton/life-book/shared/config"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/middleware"
	"github.com/SidorinAnton/life-book/shared/server"

	mv "github.com/SidorinAnton/life-book/services/gateway/internal/middleware"
)

func main() {
	env := config.String("APP_ENV", "local")
	logLevel := config.String("LOG_LEVEL", "debug")
	port := config.String("GATEWAY_HTTP_PORT", "8080")
	userSvcAddr := config.String("USER_SERVICE_ADDR", "http://localhost:8081")
	accessSecret := config.String("JWT_ACCESS_SECRET", "change_me_in_local_env")

	log := logger.New(env, logLevel)

	target, err := url.Parse(userSvcAddr)
	if err != nil {
		log.Error("invalid USER_SERVICE_ADDR", "err", err)
		os.Exit(1)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Error("proxy error", "path", r.URL.Path, "err", err, "request_id", middleware.GetRequestID(r.Context()))
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":"upstream unavailable"}`))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Публичные auth-эндпоинты
	mux.Handle("POST /api/v1/auth/register", proxy)
	mux.Handle("POST /api/v1/auth/login", proxy)
	mux.Handle("POST /api/v1/auth/refresh", proxy)
	mux.Handle("POST /api/v1/auth/logout", proxy)

	// Защищённые эндпоинты (проверяют JWT и прокидывают X-User-Id)
	jwtMiddleware := mv.JWTAuth(accessSecret)
	mux.Handle("/api/v1/", jwtMiddleware(proxy))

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
		log.Error("gateway failed", "err", err)
		os.Exit(1)
	}
}
