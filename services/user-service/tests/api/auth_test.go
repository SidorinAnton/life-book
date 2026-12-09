package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/handler"
	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/postgres"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ====

var testPool *pgxpool.Pool
var testServer *httptest.Server

// ====

// Setup для всех тестов
func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	log := logger.New("local", "debug")
	connStr := "postgres://lifebook_user_service_test:lifebook_user_service_test@localhost:5432/lifebook_user_service_test?sslmode=disable"

	// Подключаемся к тестовой БД
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, connStr)
	if err != nil {
		log.Error("failed to connect to postgres", "err", err)
		return 1
	}
	defer pool.Close()

	// Накатываем миграции
	if err := postgres.RunMigrationCommand(ctx, pool, "../../migrations", "up"); err != nil {
		log.Error("migration up failed", "err", err)
		return 1
	}

	defer func() {
		// Чистим после тестов
		downCtx, downCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer downCancel()
		if err := postgres.RunMigrationCommand(downCtx, pool, "../../migrations", "downToZero"); err != nil {
			log.Error("migration downToZero failed", "err", err)
		}
	}()

	testPool = pool
	testServer = setupTestServer(testPool)
	defer testServer.Close()

	// Запускаем тесты
	return m.Run()
}

type testDeps struct {
	authService *service.AuthService
	userStore   *repository.UserRepository
	tokenStore  *repository.RefreshTokenRepository
	cfg         service.AuthConfig
}

func setupTestDeps(pool *pgxpool.Pool) testDeps {
	userStore := repository.NewUserRepository(pool)
	tokenStore := repository.NewRefreshTokenRepository(pool)
	registrationStore := repository.NewUserRegistrationRepository(pool)
	cfg := service.AuthConfig{
		AccessSecret:  "test_access_secret",
		RefreshSecret: "test_refresh_secret",
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    7 * 24 * time.Hour,
	}
	authService := service.NewAuthService(userStore, tokenStore, registrationStore, cfg)
	return testDeps{
		authService: authService,
		userStore:   userStore,
		tokenStore:  tokenStore,
		cfg:         cfg,
	}
}

// Test serever
func setupTestServer(pool *pgxpool.Pool) *httptest.Server {
	deps := setupTestDeps(pool)
	log := logger.New("local", "debug")

	authHandler := handler.NewAuthHandler(deps.authService, log)

	// Настраиваем роутер
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", authHandler.Logout)

	return httptest.NewServer(mux)
}

// =====================================
func TestRegister(t *testing.T) {
	deps := setupTestDeps(testPool)

	email := fmt.Sprintf("register_%d@example.com", time.Now().UnixNano())
	const validPassword = "lolkek123_567_89!"

	tests := []struct {
		name       string
		request    handler.AuthCredentialsRequest
		wantStatus int
		noError    bool
	}{
		{
			name:       "valid",
			request:    handler.AuthCredentialsRequest{Email: email, Password: validPassword},
			wantStatus: http.StatusCreated,
			noError:    true,
		},
		{
			name:       "duplicate email",
			request:    handler.AuthCredentialsRequest{Email: email, Password: validPassword},
			wantStatus: http.StatusConflict,
			noError:    false,
		},
		{
			name:       "invalid email",
			request:    handler.AuthCredentialsRequest{Email: "invalid", Password: validPassword},
			wantStatus: http.StatusBadRequest,
			noError:    false,
		},
		{
			name:       "short password",
			request:    handler.AuthCredentialsRequest{Email: "register_short@example.com", Password: "123"},
			wantStatus: http.StatusBadRequest,
			noError:    false,
		},
		{
			name:       "duplicate email with invalid password",
			request:    handler.AuthCredentialsRequest{Email: email, Password: "short"},
			wantStatus: http.StatusBadRequest,
			noError:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(tt.request)
			if err != nil {
				t.Fatalf("marshal request: %v", err)
			}

			resp, err := http.Post(testServer.URL+"/api/v1/auth/register", "application/json", bytes.NewReader(body))
			if err != nil {
				t.Fatalf("make request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("status: got %d, want %d", resp.StatusCode, tt.wantStatus)
			}

			if !tt.noError {
				return
			}

			var respBody handler.AuthResponse
			if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if respBody.User == nil || respBody.Tokens == nil {
				t.Fatalf("expected non-nil user and tokens")
			}

			if respBody.User.Email != tt.request.Email {
				t.Errorf("email: got %q, want %q", respBody.User.Email, tt.request.Email)
			}

			user, err := deps.userStore.GetByID(t.Context(), respBody.User.ID)
			if err != nil {
				t.Fatalf("get user by id: %v", err)
			}

			tokens, err := deps.tokenStore.GetByHash(
				t.Context(),
				deps.authService.HashRefreshToken(respBody.Tokens.RefreshToken),
			)
			if err != nil {
				t.Fatalf("get token by hash: %v", err)
			}

			if respBody.User.ID != user.ID {
				t.Errorf("user id: got %v, want %v", respBody.User.ID, user.ID)
			}
			if respBody.User.ID != tokens.UserID {
				t.Errorf("token user id: got %v, want %v", tokens.UserID, respBody.User.ID)
			}

			token, err := jwt.Parse(respBody.Tokens.AccessToken, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return []byte(deps.cfg.AccessSecret), nil
			})
			if err != nil || !token.Valid {
				t.Fatalf("invalid access token: %v", err)
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				t.Fatalf("invalid token claims")
			}
			sub, err := claims.GetSubject()
			if err != nil || strings.TrimSpace(sub) == "" {
				t.Fatalf("invalid token subject: %v", err)
			}
			if sub != respBody.User.ID.String() {
				t.Errorf("invalid userID in token: got %q, want %q", sub, respBody.User.ID.String())
			}
		})
	}
}

func registerUser(t *testing.T, email, password string) handler.AuthResponse {
	t.Helper()
	body, _ := json.Marshal(handler.AuthCredentialsRequest{Email: email, Password: password})
	resp, err := http.Post(testServer.URL+"/api/v1/auth/register", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("register request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register status: got %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	var out handler.AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	return out
}

func TestLogin(t *testing.T) {
	const email = "login@example.com"
	const password = "supersecret123"
	_ = registerUser(t, email, password)

	tests := []struct {
		name       string
		request    handler.AuthCredentialsRequest
		wantStatus int
	}{
		{"valid", handler.AuthCredentialsRequest{Email: email, Password: password}, http.StatusOK},
		{"wrong password", handler.AuthCredentialsRequest{Email: email, Password: "wrongpass123"}, http.StatusUnauthorized},
		{"unknown user", handler.AuthCredentialsRequest{Email: "nobody@example.com", Password: "whatever123"}, http.StatusUnauthorized},
		{"invalid email", handler.AuthCredentialsRequest{Email: "not-an-email", Password: password}, http.StatusUnauthorized},
		{"empty password", handler.AuthCredentialsRequest{Email: email, Password: ""}, http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.request)
			resp, err := http.Post(testServer.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(body))
			if err != nil {
				t.Fatalf("login request: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("status: got %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			var out handler.AuthResponse
			if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
				t.Fatalf("decode login response: %v", err)
			}
			if out.Tokens == nil || out.Tokens.AccessToken == "" || out.Tokens.RefreshToken == "" {
				t.Fatalf("expected non-empty tokens")
			}
		})
	}
}

func TestRefresh(t *testing.T) {
	t.Run("valid rotation", func(t *testing.T) {
		reg := registerUser(t, "refresh@example.com", "supersecret123")
		body, _ := json.Marshal(handler.RefreshRequest{RefreshToken: reg.Tokens.RefreshToken})
		resp, err := http.Post(testServer.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("refresh request: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status: got %d, want %d", resp.StatusCode, http.StatusOK)
		}

		var out model.TokenPair
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if out.RefreshToken == reg.Tokens.RefreshToken {
			t.Fatalf("refresh token was not rotated")
		}
		if out.AccessToken == "" {
			t.Fatalf("access token is empty")
		}
	})

	t.Run("replay old refresh token", func(t *testing.T) {
		reg := registerUser(t, "refresh_replay@example.com", "supersecret123")
		// Первый refresh — успешный, старый токен теперь revoked.
		body, _ := json.Marshal(handler.RefreshRequest{RefreshToken: reg.Tokens.RefreshToken})
		resp, err := http.Post(testServer.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("refresh request: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("first refresh status: got %d, want %d", resp.StatusCode, http.StatusOK)
		}

		// Второй refresh с тем же токеном — должен быть 401.
		resp2, err := http.Post(testServer.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("second refresh request: %v", err)
		}
		defer resp2.Body.Close()
		if resp2.StatusCode != http.StatusUnauthorized {
			t.Fatalf("replay status: got %d, want %d", resp2.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("empty token", func(t *testing.T) {
		body, _ := json.Marshal(handler.RefreshRequest{RefreshToken: ""})
		resp, err := http.Post(testServer.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("refresh request: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status: got %d, want %d", resp.StatusCode, http.StatusUnauthorized)
		}
	})
}

func TestLogout(t *testing.T) {
	t.Run("valid logout", func(t *testing.T) {
		reg := registerUser(t, "logout@example.com", "supersecret123")
		body, _ := json.Marshal(handler.RefreshRequest{RefreshToken: reg.Tokens.RefreshToken})
		resp, err := http.Post(testServer.URL+"/api/v1/auth/logout", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("logout request: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("status: got %d, want %d", resp.StatusCode, http.StatusNoContent)
		}

		// После logout refresh должен вернуть 401.
		resp2, err := http.Post(testServer.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("refresh after logout: %v", err)
		}
		defer resp2.Body.Close()
		if resp2.StatusCode != http.StatusUnauthorized {
			t.Fatalf("refresh after logout: got %d, want %d", resp2.StatusCode, http.StatusUnauthorized)
		}
	})

	t.Run("logout unknown token", func(t *testing.T) {
		body, _ := json.Marshal(handler.RefreshRequest{RefreshToken: "nonexistent"})
		resp, err := http.Post(testServer.URL+"/api/v1/auth/logout", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("logout request: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status: got %d, want %d", resp.StatusCode, http.StatusUnauthorized)
		}
	})
}
