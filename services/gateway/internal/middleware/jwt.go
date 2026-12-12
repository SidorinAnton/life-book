package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/SidorinAnton/life-book/shared/httpx"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTAuth проверяет Bearer access-токен, кладёт user_id в контекст
// через shared/meta (чтобы grpcx.UnaryClientMetadata пробросил его в gRPC-metadata)
// и пускает дальше. Без валидного токена — 401 в формате httpx.ErrorBody.
func JWTAuth(accessSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Защита от подделки заголовка извне: чистим до проверки токена.
			// (Для gRPC это не важно — там metadata из ctx, но для внутренних
			// HTTP-хендлеров gateway заголовок может быть полезен.)
			r.Header.Del("X-User-Id")

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "missing authorization header")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "invalid authorization header format")
				return
			}

			rawToken := strings.TrimSpace(parts[1])
			token, err := jwt.Parse(rawToken, func(t *jwt.Token) (any, error) {
				// Строго HS256, не "любой HMAC" — защита от подмены alg.
				if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return []byte(accessSecret), nil
			})

			// Различаем "протух" и "невалиден".
			// Протух — это норма, лечится через /auth/refresh.
			// Невалиден — это подделка/битый токен, лечится только /login.
			if err != nil {
				if errors.Is(err, jwt.ErrTokenExpired) {
					httpx.WriteError(w, r, http.StatusUnauthorized, "token_expired", "access token expired")
					return
				}
				httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "invalid token")
				return
			}
			if !token.Valid {
				httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "invalid token")
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "invalid token claims")
				return
			}

			sub, err := claims.GetSubject()
			if err != nil || strings.TrimSpace(sub) == "" {
				httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "missing subject in token")
				return
			}
			if _, err := uuid.Parse(sub); err != nil {
				httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "invalid user id in token")
				return
			}

			// Кладём в контекст через shared/meta — это увидят:
			//   - логгер (contextHandler добавит user_id в каждую строку),
			//   - grpcx.UnaryClientMetadata (пробросит в gRPC metadata),
			//   - хендлеры gateway через meta.UserIDFromContext.
			ctx := meta.WithUserID(r.Context(), sub)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
