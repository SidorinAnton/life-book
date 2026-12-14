package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/SidorinAnton/life-book/shared/httpx"
	"google.golang.org/grpc/status"
)

// writeGRPCError -- единая точка маппинга gRPC в HTTP для всех хендлеров этого файла.
// Не доменная ошибка (домен остался в user-service), а именно транспортная:
// codes.* → HTTP-статус + ErrorBody. Логика — в shared/httpx.FromGRPCError.
func writeGRPCError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	// Отменённый запрос — отвечать некому, не логируем как ошибку.
	if errors.Is(err, context.Canceled) {
		return
	}

	httpStatus, machineCode, msg := httpx.FromGRPCError(err)

	// Internal/Unavailable/Deadline — логируем с контекстом (это не бизнес-ошибка),
	// остальные (4xx) — это ожидаемый флоу, шуметь не надо.
	if httpStatus >= 500 {
		log.ErrorContext(r.Context(), "upstream grpc error",
			"err", err,
			"grpc_code", status.Code(err).String(),
		)
	}

	httpx.WriteError(w, r, httpStatus, machineCode, msg)
}
