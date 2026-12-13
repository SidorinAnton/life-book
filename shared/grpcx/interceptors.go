package grpcx

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Пробрасывает request_id и user_id из context в исходящую gRPC metadata при вызове другого сервиса
func UnaryClientMetadata() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		ctx = meta.AppendOutgoingMetadata(ctx)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// Извлекает request_id и user_id из входящей gRPC metadata и кладёт их в context.Context для хендлера, сервиса и логгера.
func UnaryServerMetadata() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx = meta.ExtractIncomingMetadata(ctx)
		return handler(ctx, req)
	}
}

// Проверяет, что в контексте присутствует валидный UUID пользователя
// (выставленный UnaryServerMetadata из входящей metadata x-user-id),
// для всех методов, кроме явно указанных как публичные.
//
// В реальности для authN/authZ между сервисами часто используют
// mTLS + SPIFFE/SPIRE или JWT/token exchange на уровне service mesh/gateway
func UnaryServerRequireUserIDExcept(publicMethods ...string) grpc.UnaryServerInterceptor {
	publicSet := make(map[string]struct{}, len(publicMethods))
	for _, m := range publicMethods {
		publicSet[m] = struct{}{}
	}
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if _, isPublic := publicSet[info.FullMethod]; isPublic {
			return handler(ctx, req)
		}

		userID, ok := meta.UserIDFromContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing user id in metadata")
		}
		if _, err := uuid.Parse(userID); err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid user id format")
		}
		return handler(ctx, req)
	}
}

// Проверяет, что в контексте ВСЕХ методов присутствует валидный UUID пользователя
func UnaryServerRequireUserIDAll() grpc.UnaryServerInterceptor {
	return UnaryServerRequireUserIDExcept()
}

// UnaryServerLogging логирует каждый gRPC-вызов, его статус и длительность
func UnaryServerLogging(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()

		resp, err := handler(ctx, req)

		code := status.Code(err)
		attrs := []any{
			"method", info.FullMethod,
			"grpc_code", code.String(),
			"duration_ms", time.Since(start).Milliseconds(),
		}
		if err != nil {
			attrs = append(attrs, "error", err.Error())
			log.WarnContext(ctx, "grpc request failed", attrs...)
			return resp, err
		}

		log.InfoContext(ctx, "grpc request completed", attrs...)
		return resp, nil
	}
}

// Перехватывает панику внутри gRPC-хендлера и превращает её в gRPC Internal error вместо падения всего процесса
func UnaryServerRecovery(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		defer func() {
			if rec := recover(); rec != nil {
				log.ErrorContext(ctx, "panic recovered in grpc handler",
					"method", info.FullMethod,
					"panic", rec,
					"stack", string(debug.Stack()),
				)
				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()

		return handler(ctx, req)
	}
}
