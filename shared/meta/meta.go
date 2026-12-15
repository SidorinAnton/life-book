package meta

import (
	"context"
	"fmt"
	"strings"

	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
)

const (
	// UserID — идентификатор пользователя, выставленный gateway после проверки JWT.
	// Внутренние сервисы читают его из контекста/metadata, но никогда не выставляют сами.
	UserID = "x-user-id"

	// RequestID — сквозной идентификатор запроса для корреляции логов и ответов.
	RequestID = "x-request-id"

	// TraceID и SpanID — идентификаторы трассировки запроса между сервисами.
	TraceID = "x-trace-id"
	SpanID  = "x-span-id"
)

type requestIDCtxKey struct{}
type userIDCtxKey struct{}
type traceIDCtxKey struct{}
type spanIDCtxKey struct{}

// Кладёт request_id в context
func WithRequestID(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, requestIDCtxKey{}, reqID)
}

// Достаёт request_id из context
func RequestIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(requestIDCtxKey{}).(string)
	return v, ok && v != ""
}

// Кладёт user_id в context
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDCtxKey{}, userID)
}


func ExtractUserID(ctx context.Context) (uuid.UUID, error) {
	rawID, ok := UserIDFromContext(ctx)
	if !ok || strings.TrimSpace(rawID) == "" {
		return uuid.Nil, fmt.Errorf("%w: missing user_id in context", shaerrors.ErrInvalidInput)
	}
	id, err := uuid.Parse(rawID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: invalid user_id format", shaerrors.ErrInvalidInput)
	}
	return id, nil
}


// Достаёт user_id из context
func UserIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(userIDCtxKey{}).(string)
	return v, ok && v != ""
}

// Кладёт trace_id в context
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDCtxKey{}, traceID)
}

// Достаёт trace_id из context
func TraceIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(traceIDCtxKey{}).(string)
	return v, ok && v != ""
}

// Кладёт span_id в context
func WithSpanID(ctx context.Context, spanID string) context.Context {
	return context.WithValue(ctx, spanIDCtxKey{}, spanID)
}

// Достаёт span_id из context
func SpanIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(spanIDCtxKey{}).(string)
	return v, ok && v != ""
}

// Переносит request_id, user_id, trace_id и span_id из контекста в исходящую gRPC metadata
func AppendOutgoingMetadata(ctx context.Context) context.Context {
	var pairs []string

	if reqID, ok := RequestIDFromContext(ctx); ok {
		pairs = append(pairs, RequestID, reqID)
	}
	if userID, ok := UserIDFromContext(ctx); ok {
		pairs = append(pairs, UserID, userID)
	}
	if traceID, ok := TraceIDFromContext(ctx); ok {
		pairs = append(pairs, TraceID, traceID)
	}
	if spanID, ok := SpanIDFromContext(ctx); ok {
		pairs = append(pairs, SpanID, spanID)
	}

	if len(pairs) == 0 {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, pairs...)
}

// Читает идентификаторы из входящей gRPC metadata и кладёт их в context. В gRPC ключи metadata всегда в нижнем регистре
func ExtractIncomingMetadata(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}

	if vals := md.Get(RequestID); len(vals) > 0 && vals[0] != "" {
		ctx = WithRequestID(ctx, vals[0])
	}
	if vals := md.Get(UserID); len(vals) > 0 && vals[0] != "" {
		ctx = WithUserID(ctx, vals[0])
	}
	if vals := md.Get(TraceID); len(vals) > 0 && vals[0] != "" {
		ctx = WithTraceID(ctx, vals[0])
	}
	if vals := md.Get(SpanID); len(vals) > 0 && vals[0] != "" {
		ctx = WithSpanID(ctx, vals[0])
	}

	return ctx
}
