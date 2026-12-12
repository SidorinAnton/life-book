package httpx

import (
	"encoding/json"
	"net/http"
)

// DecodeJSON читает JSON из тела запроса в dst.
// DisallowUnknownFields — строгий режим: лишние поля → ошибка.
// Для публичного API gateway это спорно (фронт может прислать новое поле,
// а старый бекенд упадёт), но для внутренних/учебных эндпоинтов — ок.
// В реальности часто делают мягкий режим и игнорируют лишние поля.
func DecodeJSON(r *http.Request, dst any) error {
	defer func() { _ = r.Body.Close() }()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// WriteJSON пишет payload как JSON с указанным статусом.
// Используется и для успешных ответов, и (через WriteError) для ошибок.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
