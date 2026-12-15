package grpcx

import (
	"context"
	"errors"

	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MapError превращает доменную ошибку в gRPC-статус.
// Пока тут только общие кейсы; сервис-специфичные маппинги (ErrUserBlocked)
// остаются в хендлере сервиса, потому что shared не должен знать про user-service, tag-service и т.д.
func MapError(err error) error {
	switch {
	case errors.Is(err, shaerrors.ErrInvalidInput):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, shaerrors.ErrUserBlocked):
		return status.Error(codes.PermissionDenied, "user is blocked")

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		// log.ErrorContext(ctx, "unhandled error")
		return status.Error(codes.Internal, "internal server error")
	}
}
