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

	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/middleware"
	"github.com/SidorinAnton/life-book/shared/server"
)

func main() {
	env := getEnv("APP_ENV", "local")
	logLevel := getEnv("LOG_LEVEL", "debug")
	port := getEnv("GATEWAY_HTTP_PORT", "8080")
	userSvcAddr := getEnv("USER_SERVICE_ADDR", "http://localhost:8081")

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
	mux.Handle("/auth/", proxy)

	handler := middleware.RequestID(middleware.Logging(log)(mux))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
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

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
