package httpx

import (
	"net/http"

	"github.com/SidorinAnton/life-book/shared/meta"
)

// ErrorBody — единый формат ошибки для всех HTTP-ответов gateway.
// Фронт ВСЕГДА парсит эту структуру, независимо от эндпоинта.
// Code — машинный контракт (фронт может switch'ить по нему),
// Message — человекочитаемое (можно показать юзеру),
// RequestID — для саппорта ("скажите этот id"),
// Warnings — для BFF partial failure (200 + warnings[]).
type ErrorBody struct {
	Code      string   `json:"code"`
	Message   string   `json:"message"`
	RequestID string   `json:"request_id,omitempty"`
	Warnings  []string `json:"warnings,omitempty"`
}

// WriteError пишет стандартизованную ошибку в ответ.
// request_id берётся из контекста (его туда положил middleware RequestID).
func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	reqID, _ := meta.RequestIDFromContext(r.Context())
	WriteJSON(w, status, ErrorBody{
		Code:      code,
		Message:   message,
		RequestID: reqID,
	})
}
