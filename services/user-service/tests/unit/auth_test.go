package unit_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	testAccessSecret  = "test_access_secret"
	testRefreshSecret = "test_refresh_secret"
)

func newTestAuthService(t *testing.T, users *mockUserStore, tokens *mockRefreshTokenStore, register *mockRegistrationStore) *service.AuthService {
	t.Helper()
	return service.NewAuthService(users, tokens, register, service.AuthConfig{
		AccessSecret:  testAccessSecret,
		RefreshSecret: testRefreshSecret,
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    7 * 24 * time.Hour,
		BcryptCost:    bcrypt.MinCost, // ускоряем тесты, безопасность тут не проверяем
	})
}

// ---------- Register ----------

func TestRegister_Validation(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{"empty email", "", "validpass123", service.ErrInvalidInput},
		{"no at", "invalid", "validpass123", service.ErrInvalidInput},
		{"no dot", "a@b", "validpass123", service.ErrInvalidInput},
		{"short password", "user@example.com", "1234567", service.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Store не должен вызываться вовсе — если вызовется, тест упадёт с nil panic
			svc := newTestAuthService(t,
				&mockUserStore{},
				&mockRefreshTokenStore{},
				&mockRegistrationStore{},
			)
			_, _, err := svc.Register(context.Background(), tt.email, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got err %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRegister_NormalizesEmail(t *testing.T) {
	var gotEmail string
	reg := &mockRegistrationStore{
		registerFn: func(ctx context.Context, email, passwordHash, tokenHash string, tokenExpiresAt time.Time) (*model.RegistrationResult, error) {
			gotEmail = email
			return &model.RegistrationResult{
				User:  &model.User{ID: uuid.New(), Email: email},
				Token: &model.RefreshToken{ID: uuid.New(), UserID: uuid.New()},
			}, nil
		},
	}
	svc := newTestAuthService(t, &mockUserStore{}, &mockRefreshTokenStore{}, reg)

	_, _, err := svc.Register(context.Background(), "  USER@Example.COM  ", "validpass123")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if gotEmail != "user@example.com" {
		t.Errorf("email not normalized: got %q", gotEmail)
	}
}

func TestRegister_HashesPassword(t *testing.T) {
	var gotHash string
	reg := &mockRegistrationStore{
		registerFn: func(ctx context.Context, email, passwordHash, tokenHash string, tokenExpiresAt time.Time) (*model.RegistrationResult, error) {
			gotHash = passwordHash
			return &model.RegistrationResult{
				User:  &model.User{ID: uuid.New(), Email: email},
				Token: &model.RefreshToken{ID: uuid.New()},
			}, nil
		},
	}
	svc := newTestAuthService(t, &mockUserStore{}, &mockRefreshTokenStore{}, reg)

	const password = "validpass123"
	if _, _, err := svc.Register(context.Background(), "user@example.com", password); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if gotHash == password {
		t.Fatalf("password was not hashed")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(gotHash), []byte(password)); err != nil {
		t.Fatalf("hash does not match password: %v", err)
	}
}

func TestRegister_PassesHashedRefreshToken(t *testing.T) {
	var gotTokenHash string
	reg := &mockRegistrationStore{
		registerFn: func(ctx context.Context, email, passwordHash, tokenHash string, tokenExpiresAt time.Time) (*model.RegistrationResult, error) {
			gotTokenHash = tokenHash
			return &model.RegistrationResult{
				User:  &model.User{ID: uuid.New(), Email: email},
				Token: &model.RefreshToken{ID: uuid.New()},
			}, nil
		},
	}
	svc := newTestAuthService(t, &mockUserStore{}, &mockRefreshTokenStore{}, reg)

	_, pair, err := svc.Register(context.Background(), "user@example.com", "validpass123")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if pair.RefreshToken == "" {
		t.Fatalf("empty refresh token")
	}
	if gotTokenHash == pair.RefreshToken {
		t.Fatalf("raw refresh token was passed to store, expected hash")
	}
	// Проверяем, что переданный хэш соответствует сырому токену
	if want := svc.HashRefreshToken(pair.RefreshToken); want != gotTokenHash {
		t.Fatalf("token hash mismatch: got %q, want %q", gotTokenHash, want)
	}
}

func TestRegister_UserAlreadyExists(t *testing.T) {
	reg := &mockRegistrationStore{
		registerFn: func(ctx context.Context, email, passwordHash, tokenHash string, tokenExpiresAt time.Time) (*model.RegistrationResult, error) {
			return nil, repository.ErrUserAlreadyExists
		},
	}
	svc := newTestAuthService(t, &mockUserStore{}, &mockRefreshTokenStore{}, reg)

	_, _, err := svc.Register(context.Background(), "user@example.com", "validpass123")
	if !errors.Is(err, repository.ErrUserAlreadyExists) {
		t.Fatalf("got err %v, want ErrUserAlreadyExists", err)
	}
}

// ---------- Login ----------

func TestLogin_InvalidCredentials(t *testing.T) {
	validHash, _ := bcrypt.GenerateFromPassword([]byte("correctpass123"), bcrypt.MinCost)

	tests := []struct {
		name  string
		users *mockUserStore
		email string
		pass  string
	}{
		{
			name:  "unknown user",
			users: &mockUserStore{getByEmailFn: func(ctx context.Context, email string) (*model.User, error) { return nil, repository.ErrUserNotFound }},
			email: "nobody@example.com",
			pass:  "whatever123",
		},
		{
			name: "wrong password",
			users: &mockUserStore{getByEmailFn: func(ctx context.Context, email string) (*model.User, error) {
				return &model.User{ID: uuid.New(), Email: email, PasswordHash: string(validHash)}, nil
			}},
			email: "user@example.com",
			pass:  "wrongpass123",
		},
		{
			name: "empty password",
			users: &mockUserStore{getByEmailFn: func(ctx context.Context, email string) (*model.User, error) {
				return &model.User{ID: uuid.New(), Email: email, PasswordHash: string(validHash)}, nil
			}},
			email: "user@example.com",
			pass:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := &mockRefreshTokenStore{
				createFn: func(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
					t.Fatalf("token store must not be called on failed login")
					return nil, nil
				},
			}
			svc := newTestAuthService(t, tt.users, tokens, &mockRegistrationStore{})
			_, _, err := svc.Login(context.Background(), tt.email, tt.pass)
			if !errors.Is(err, service.ErrInvalidCredentials) {
				t.Fatalf("got err %v, want ErrInvalidCredentials", err)
			}
		})
	}
}

func TestLogin_Success(t *testing.T) {
	validHash, _ := bcrypt.GenerateFromPassword([]byte("correctpass123"), bcrypt.MinCost)
	userID := uuid.New()
	users := &mockUserStore{
		getByEmailFn: func(ctx context.Context, email string) (*model.User, error) {
			return &model.User{ID: userID, Email: email, PasswordHash: string(validHash)}, nil
		},
	}
	var createdUserID uuid.UUID
	tokens := &mockRefreshTokenStore{
		createFn: func(ctx context.Context, uid uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
			createdUserID = uid
			return &model.RefreshToken{ID: uuid.New(), UserID: uid, TokenHash: tokenHash}, nil
		},
	}
	svc := newTestAuthService(t, users, tokens, &mockRegistrationStore{})

	_, pair, err := svc.Login(context.Background(), "user@example.com", "correctpass123")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if createdUserID != userID {
		t.Errorf("token created for wrong user: got %v, want %v", createdUserID, userID)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatalf("empty tokens")
	}
}

// ---------- Refresh ----------

func TestRefresh_InvalidToken(t *testing.T) {
	tests := []struct {
		name   string
		raw    string
		tokens *mockRefreshTokenStore
	}{
		{
			name: "empty",
			raw:  "",
			tokens: &mockRefreshTokenStore{
				getByHashFn: func(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
					t.Fatalf("store must not be called for empty token")
					return nil, nil
				},
			},
		},
		{
			name: "not found",
			raw:  "some-token",
			tokens: &mockRefreshTokenStore{
				getByHashFn: func(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
					return nil, repository.ErrTokenNotFound
				},
			},
		},
		{
			name: "revoked",
			raw:  "some-token",
			tokens: &mockRefreshTokenStore{
				getByHashFn: func(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
					now := time.Now()
					return &model.RefreshToken{
						ID:        uuid.New(),
						UserID:    uuid.New(),
						ExpiresAt: now.Add(time.Hour),
						RevokedAt: &now,
					}, nil
				},
			},
		},
		{
			name: "expired",
			raw:  "some-token",
			tokens: &mockRefreshTokenStore{
				getByHashFn: func(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
					return &model.RefreshToken{
						ID:        uuid.New(),
						UserID:    uuid.New(),
						ExpiresAt: time.Now().Add(-time.Hour),
					}, nil
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := newTestAuthService(t, &mockUserStore{}, tt.tokens, &mockRegistrationStore{})
			_, err := svc.Refresh(context.Background(), tt.raw)
			if !errors.Is(err, service.ErrInvalidToken) {
				t.Fatalf("got err %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestRefresh_Rotates(t *testing.T) {
	userID := uuid.New()
	const oldRaw = "old-raw-refresh-token"

	var rotatedOldHash, rotatedNewHash string
	var rotatedUserID uuid.UUID
	tokens := &mockRefreshTokenStore{
		getByHashFn: func(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
			return &model.RefreshToken{
				ID:        uuid.New(),
				UserID:    userID,
				TokenHash: tokenHash,
				ExpiresAt: time.Now().Add(time.Hour),
			}, nil
		},
		rotateFn: func(ctx context.Context, oldTokenHash string, uid uuid.UUID, newTokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
			rotatedOldHash = oldTokenHash
			rotatedNewHash = newTokenHash
			rotatedUserID = uid
			return &model.RefreshToken{ID: uuid.New(), UserID: uid, TokenHash: newTokenHash, ExpiresAt: expiresAt}, nil
		},
	}
	svc := newTestAuthService(t, &mockUserStore{}, tokens, &mockRegistrationStore{})

	pair, err := svc.Refresh(context.Background(), oldRaw)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if rotatedOldHash != svc.HashRefreshToken(oldRaw) {
		t.Errorf("old hash mismatch")
	}
	if rotatedNewHash == rotatedOldHash {
		t.Errorf("new hash equals old, no rotation happened")
	}
	if rotatedUserID != userID {
		t.Errorf("rotated for wrong user: got %v, want %v", rotatedUserID, userID)
	}
	if pair.RefreshToken == "" || pair.AccessToken == "" {
		t.Fatalf("empty tokens in pair")
	}
	if svc.HashRefreshToken(pair.RefreshToken) != rotatedNewHash {
		t.Errorf("returned raw token does not match stored hash")
	}
}

// ---------- Logout ----------

func TestLogout(t *testing.T) {
	t.Run("empty token", func(t *testing.T) {
		tokens := &mockRefreshTokenStore{
			revokeByHashFn: func(ctx context.Context, tokenHash string) error {
				t.Fatalf("store must not be called for empty token")
				return nil
			},
		}
		svc := newTestAuthService(t, &mockUserStore{}, tokens, &mockRegistrationStore{})
		err := svc.Logout(context.Background(), "")
		if !errors.Is(err, service.ErrInvalidToken) {
			t.Fatalf("got err %v, want ErrInvalidToken", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		tokens := &mockRefreshTokenStore{
			revokeByHashFn: func(ctx context.Context, tokenHash string) error {
				return repository.ErrTokenNotFound
			},
		}
		svc := newTestAuthService(t, &mockUserStore{}, tokens, &mockRegistrationStore{})
		err := svc.Logout(context.Background(), "some-token")
		if !errors.Is(err, service.ErrInvalidToken) {
			t.Fatalf("got err %v, want ErrInvalidToken", err)
		}
	})

	t.Run("ok", func(t *testing.T) {
		var revoked string
		tokens := &mockRefreshTokenStore{
			revokeByHashFn: func(ctx context.Context, tokenHash string) error {
				revoked = tokenHash
				return nil
			},
		}
		svc := newTestAuthService(t, &mockUserStore{}, tokens, &mockRegistrationStore{})
		const raw = "some-token"
		if err := svc.Logout(context.Background(), raw); err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if revoked != svc.HashRefreshToken(raw) {
			t.Errorf("revoked hash mismatch")
		}
	})
}
