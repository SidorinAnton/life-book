package observability

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// Check -- функция проверки зависимости. Возвращает nil, если всё ок.
// Имя используется в JSON-ответе /readyz (например, {"postgres": "ok"}).
type Check func(ctx context.Context) error

// HealthHandler обслуживает /healthz (liveness) и /readyz (readiness).
//
// /healthz -- процесс жив? Обычно всегда 200, если горутины не зависли.
// Можно добавить проверку "relay не завис" (last_tick_at не старше N).
//
// /readyz -- могу ли я обрабатывать работу? Проверяет зависимости
// (Postgres ping, Kafka metadata). Если хоть одна упала -- 503.
//
// В реальности:
//   - /healthz и /readyz часто разделяют: liveness -- "перезапусти меня",
//     readiness -- "не шли мне трафик". В k8s это разные probe с разными
//     параметрами (initialDelaySeconds, periodSeconds, failureThreshold).
//   - /readyz может возвращать JSON с деталями (какая зависимость упала) --
//     удобно для отладки. /healthz -- обычно просто 200 "ok".
//   - Метрики (Prometheus) -- отдельный /metrics, не смешивать с health.
type HealthHandler struct {
	logger *slog.Logger
	checks map[string]Check
	mu     sync.RWMutex
}

func NewHealthHandler(logger *slog.Logger) *HealthHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &HealthHandler{logger: logger, checks: make(map[string]Check)}
}

// RegisterCheck добавляет проверку зависимости для /readyz.
// Вызывается при wiring в main.go: h.RegisterCheck("postgres", ...).
func (h *HealthHandler) RegisterCheck(name string, check Check) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.checks[name] = check
}

// Liveness -- обработчик /healthz. Всегда 200, если процесс жив.
// В реальности сюда можно добавить проверку "горутины не зависли"
// (например, last_activity_at не старше N минут)
func (h *HealthHandler) Liveness(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// Readiness -- обработчик /readyz. Проверяет все зарегистрированные checks.
// Если хоть один упал -- 503 с JSON-деталями.
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	h.mu.RLock()
	checks := make(map[string]Check, len(h.checks))
	for k, v := range h.checks {
		checks[k] = v
	}
	h.mu.RUnlock()

	results := make(map[string]string, len(checks))
	allOK := true
	for name, check := range checks {
		if err := check(ctx); err != nil {
			results[name] = "error: " + err.Error()
			allOK = false
			h.logger.WarnContext(r.Context(), "readiness check failed", "check", name, "error", err)
		} else {
			results[name] = "ok"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if !allOK {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": map[bool]string{true: "ready", false: "not_ready"}[allOK],
		"checks": results,
	})
}

// Handler возвращает http.Handler с /healthz, /readyz и /metrics.
// Удобно для wiring: mux := observability.NewMux(healthHandler, metricsHandler).
func (h *HealthHandler) Handler() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.Liveness)
	mux.HandleFunc("GET /readyz", h.Readiness)
	return mux
}
