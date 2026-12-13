package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/shared/httpx"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testAccessSecret = "super-secret-for-unit-tests"

func signToken(t *testing.T, method jwt.SigningMethod, secret string, claims jwt.Claims) string {
	t.Helper()
	token := jwt.NewWithClaims(method, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func decodeErrorBody(t *testing.T, rec *httptest.ResponseRecorder) httpx.ErrorBody {
	t.Helper()
	var body httpx.ErrorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	return body
}

func TestJWTAuth_RejectsInvalidOrExpiredTokens(t *testing.T) {
	validUserID := uuid.New().String()
	now := time.Now().UTC()

	// В реальности при использовании асимметричных ключей (RS256/EdDSA) в тестах также проверяют
	// несовпадение issuer/audience и отказ при неизвестном kid.
	expiredToken := signToken(t, jwt.SigningMethodHS256, testAccessSecret, jwt.MapClaims{
		"sub": validUserID,
		"exp": now.Add(-1 * time.Minute).Unix(),
		"iat": now.Add(-16 * time.Minute).Unix(),
	})

	wrongSecretToken := signToken(t, jwt.SigningMethodHS256, "another-secret", jwt.MapClaims{
		"sub": validUserID,
		"exp": now.Add(15 * time.Minute).Unix(),
	})

	wrongAlgToken := signToken(t, jwt.SigningMethodHS512, testAccessSecret, jwt.MapClaims{
		"sub": validUserID,
		"exp": now.Add(15 * time.Minute).Unix(),
	})

	missingSubToken := signToken(t, jwt.SigningMethodHS256, testAccessSecret, jwt.MapClaims{
		"exp": now.Add(15 * time.Minute).Unix(),
	})

	invalidUUIDSubToken := signToken(t, jwt.SigningMethodHS256, testAccessSecret, jwt.MapClaims{
		"sub": "not-a-uuid",
		"exp": now.Add(15 * time.Minute).Unix(),
	})

	tests := []struct {
		name       string
		authHeader string
		wantCode   string
	}{
		{
			name:       "missing authorization header",
			authHeader: "",
			wantCode:   "unauthenticated",
		},
		{
			name:       "non-bearer scheme",
			authHeader: "Basic dXNlcjpwYXNz",
			wantCode:   "unauthenticated",
		},
		{
			name:       "empty bearer token",
			authHeader: "Bearer   ",
			wantCode:   "unauthenticated",
		},
		{
			name:       "malformed jwt",
			authHeader: "Bearer not.a.jwt",
			wantCode:   "unauthenticated",
		},
		{
			name:       "wrong signing secret",
			authHeader: "Bearer " + wrongSecretToken,
			wantCode:   "unauthenticated",
		},
		{
			name:       "unexpected signing algorithm HS512",
			authHeader: "Bearer " + wrongAlgToken,
			wantCode:   "unauthenticated",
		},
		{
			name:       "expired token returns token_expired",
			authHeader: "Bearer " + expiredToken,
			wantCode:   "token_expired",
		},
		{
			name:       "missing subject claim",
			authHeader: "Bearer " + missingSubToken,
			wantCode:   "unauthenticated",
		},
		{
			name:       "subject is not a valid UUID",
			authHeader: "Bearer " + invalidUUIDSubToken,
			wantCode:   "unauthenticated",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				w.WriteHeader(http.StatusOK)
			})

			mw := JWTAuth(testAccessSecret)(next)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			rec := httptest.NewRecorder()
			mw.ServeHTTP(rec, req)

			if nextCalled {
				t.Fatal("next handler must not be called for unauthorized request")
			}
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status: got %d, want %d", rec.Code, http.StatusUnauthorized)
			}

			errBody := decodeErrorBody(t, rec)
			if errBody.Code != tt.wantCode {
				t.Errorf("error code: got %q, want %q", errBody.Code, tt.wantCode)
			}
		})
	}
}

func TestJWTAuth_ValidToken_SetsUserIDAndStripsIncomingHeader(t *testing.T) {
	expectedUserID := uuid.New().String()
	now := time.Now().UTC()

	rawToken := signToken(t, jwt.SigningMethodHS256, testAccessSecret, jwt.MapClaims{
		"sub":  expectedUserID,
		"role": "user",
		"exp":  now.Add(15 * time.Minute).Unix(),
		"iat":  now.Unix(),
	})

	var gotUserIDFromCtx string
	var gotUserIDOK bool
	var headerInsideNext string

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserIDFromCtx, gotUserIDOK = meta.UserIDFromContext(r.Context())
		headerInsideNext = r.Header.Get("X-User-Id")
		w.WriteHeader(http.StatusOK)
	})

	mw := JWTAuth(testAccessSecret)(next)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	req.Header.Set("Authorization", "Bearer "+rawToken)
	
	// Пытаемся подсунуть чужой X-User-Id снаружи: middleware должен его стереть до проверки.
	req.Header.Set("X-User-Id", uuid.New().String())

	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusOK)
	}
	if !gotUserIDOK || gotUserIDFromCtx != expectedUserID {
		t.Errorf("user_id in context: got (%q, %v), want (%q, true)", gotUserIDFromCtx, gotUserIDOK, expectedUserID)
	}
	if headerInsideNext != "" {
		t.Errorf("expected incoming X-User-Id header to be stripped, got %q", headerInsideNext)
	}
}
