package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"github.com/SidorinAnton/life-book/shared/meta"
)

// contextHandler оборачивает любой slog.Handler и автоматически добавляет
// поля корреляции (request_id, user_id, trace_id, span_id) из context.Context
// при вызове *Context методов
type contextHandler struct {
	next slog.Handler
}

func (h *contextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *contextHandler) Handle(ctx context.Context, r slog.Record) error {
	if ctx != nil {
		if reqID, ok := meta.RequestIDFromContext(ctx); ok {
			r.AddAttrs(slog.String("request_id", reqID))
		}
		if userID, ok := meta.UserIDFromContext(ctx); ok {
			r.AddAttrs(slog.String("user_id", userID))
		}
		if traceID, ok := meta.TraceIDFromContext(ctx); ok {
			r.AddAttrs(slog.String("trace_id", traceID))
		}
		if spanID, ok := meta.SpanIDFromContext(ctx); ok {
			r.AddAttrs(slog.String("span_id", spanID))
		}
		// В реальности через OpenTelemetry SDK сюда же добавляется чтение SpanContext из ctx,
		// чтобы не дублировать ручную прокидку trace_id/span_id.
	}
	return h.next.Handle(ctx, r)
}

func (h *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextHandler{next: h.next.WithAttrs(attrs)}
}

func (h *contextHandler) WithGroup(name string) slog.Handler {
	return &contextHandler{next: h.next.WithGroup(name)}
}

func New(env string, level string) *slog.Logger {
	var lvl slog.Level

	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		lvl = slog.LevelDebug
	case "info":
		lvl = slog.LevelInfo
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: lvl}

	// В локальной разработке удобнее читаемый текст, в остальных окружениях — JSON для Loki/сборщиков логов
	var baseHandler slog.Handler
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "local", "dev":
		baseHandler = slog.NewTextHandler(os.Stdout, opts)
	default:
		baseHandler = slog.NewJSONHandler(os.Stdout, opts)
	}

	return slog.New(&contextHandler{next: baseHandler})
}
