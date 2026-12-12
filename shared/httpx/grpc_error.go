package httpx

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// FromGRPCError превращает gRPC-статус в (HTTP-статус, машинный код, сообщение).
// Используется в gateway: получили ошибку от gRPC-клиента → отдали фронту HTTP.
// Message для Internal/Unavailable/Deadline НЕ пробрасываем из st.Message() —
// там могут быть внутренние детали (DSN, SQL, стек). Для остальных — можно.
func FromGRPCError(err error) (int, string, string) {
	st, ok := status.FromError(err)
	if !ok {
		return http.StatusInternalServerError, "internal", "internal server error"
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return http.StatusBadRequest, "invalid_argument", st.Message()
	case codes.AlreadyExists:
		return http.StatusConflict, "already_exists", st.Message()
	case codes.Unauthenticated:
		return http.StatusUnauthorized, "unauthenticated", st.Message()
	case codes.PermissionDenied:
		return http.StatusForbidden, "permission_denied", st.Message()
	case codes.NotFound:
		return http.StatusNotFound, "not_found", st.Message()
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout, "timeout", "upstream timeout"
	case codes.Unavailable:
		return http.StatusServiceUnavailable, "unavailable", "service unavailable"
	default:
		return http.StatusInternalServerError, "internal", "internal server error"
	}
}
