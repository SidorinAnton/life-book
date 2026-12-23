package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	testAccessSecret  = "test_access_secret"
	testRefreshSecret = "test_refresh_secret"
)

func newTestAuthService(t *testing.T, users *mockUserStore, tokens *mockRefreshTokenStore, register *mockRegistrationStore) *AuthService {
	t.Helper()
	// В реальности в тестах иногда оборачивают time.Now в провайдер часов (clock),
	// чтобы детерминированно проверять истечение TTL без sleep и привязки к реальному времени.
	return NewAuthService(users, tokens, register, AuthConfig{
		AccessSecret:  testAccessSecret,
		RefreshSecret: testRefreshSecret,
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    7 * 24 * time.Hour,
		BcryptCost:    bcrypt.MinCost,
	})
}

func TestRegister_ValidationAndNormalization(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{name: "empty email", email: "", password: "validpass123", wantErr: shaerrors.ErrInvalidInput},
		{name: "no @", email: "invalid", password: "validpass123", wantErr: shaerrors.ErrInvalidInput},
		{name: "no dot", email: "user@localhost", password: "validpass123", wantErr: shaerrors.ErrInvalidInput},
		{name: "short password", email: "user@example.com", password: "1234567", wantErr: shaerrors.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			regCalled := false
			reg := &mockRegistrationStore{
				registerFn: func(
					ctx context.Context,
					params repository.CreateRegistrationParams,
					_ repository.OutboxRecordBuilder,
				) (*model.RegistrationResult, error) {
					regCalled = true
					return nil, nil
				},
			}
			svc := newTestAuthService(t, &mockUserStore{}, &mockRefreshTokenStore{}, reg)

			_, _, err := svc.Register(context.Background(), tt.email, tt.password, nil, nil)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got err %v, want %v", err, tt.wantErr)
			}
			if regCalled {
				t.Fatal("registration store must not be called when validation fails")
			}
		})
	}
}

func TestRegister_Success_HashesPasswordAndRefreshToken(t *testing.T) {
	var gotEmail, gotPassHash, gotTokenHash string
	userID := uuid.New()

	reg := &mockRegistrationStore{
		// Сигнатура registerFn изменилась: добавился buildOutbox.
		// Здесь проверяем, что сервис передал непустой buildOutbox (callback),
		// и что сам callback собирает валидный OutboxRecord для user.registered.
		registerFn: func(ctx context.Context, params repository.CreateRegistrationParams, buildOutbox repository.OutboxRecordBuilder) (*model.RegistrationResult, error) {
			gotEmail = params.Email
			gotPassHash = params.PasswordHash
			gotTokenHash = params.TokenHash
			// Проверяем, что сервис передал callback (не nil)
			// Иначе outbox не запишется, и событие user.registered потеряется
			if buildOutbox == nil {
				t.Fatal("expected non-nil outbox record builder")
			}
			user := &model.User{ID: userID, Email: params.Email, Role: model.RoleUser, Status: model.StatusActive}
			// Вызываем callback, как это сделал бы репозиторий внутри транзакции
			rec, err := buildOutbox(user)
			if err != nil {
				t.Fatalf("buildOutbox failed: %v", err)
			}
			if rec.EventType != "user.registered" {
				t.Errorf("outbox event_type: got %q, want %q", rec.EventType, "user.registered")
			}
			if rec.Topic != "user.registered" {
				t.Errorf("outbox topic: got %q, want %q", rec.Topic, "user.registered")
			}
			if rec.PartitionKey != userID.String() {
				t.Errorf("outbox partition_key: got %q, want %q", rec.PartitionKey, userID.String())
			}
			if rec.EventID == "" {
				t.Error("outbox event_id must be non-empty")
			}
			if len(rec.Payload) == 0 {
				t.Error("outbox payload must be non-empty (protobuf bytes)")
			}
			return &model.RegistrationResult{
				User:    user,
				Token:   &model.RefreshToken{ID: uuid.New(), UserID: userID, TokenHash: params.TokenHash, ExpiresAt: params.TokenExpiresAt},
				Profile: &model.Profile{ID: uuid.New(), UserID: userID},
			}, nil
		},
	}

	svc := newTestAuthService(t, &mockUserStore{}, &mockRefreshTokenStore{}, reg)
	const rawPass = "validpass123"

	user, pair, err := svc.Register(context.Background(), "  USER@Example.COM  ", rawPass, nil, nil)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if gotEmail != "user@example.com" {
		t.Errorf("normalized email: got %q, want %q", gotEmail, "user@example.com")
	}
	if gotPassHash == rawPass {
		t.Fatal("password must be hashed before saving")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(gotPassHash), []byte(rawPass)); err != nil {
		t.Fatalf("password hash mismatch: %v", err)
	}
	if pair.RefreshToken == "" || pair.AccessToken == "" {
		t.Fatal("expected non-empty access and refresh tokens")
	}
	if gotTokenHash == pair.RefreshToken {
		t.Fatal("raw refresh token must not be stored directly")
	}
	if wantHash := svc.HashRefreshToken(pair.RefreshToken); gotTokenHash != wantHash {
		t.Errorf("refresh token hash mismatch: got %q, want %q", gotTokenHash, wantHash)
	}
	if user.ID != userID {
		t.Errorf("user id: got %v, want %v", user.ID, userID)
	}
}

func TestRegister_UserAlreadyExists(t *testing.T) {
	reg := &mockRegistrationStore{
		registerFn: func(
			ctx context.Context,
			params repository.CreateRegistrationParams,
			_ repository.OutboxRecordBuilder,
		) (*model.RegistrationResult, error) {
			return nil, repository.ErrUserAlreadyExists
		},
	}
	svc := newTestAuthService(t, &mockUserStore{}, &mockRefreshTokenStore{}, reg)

	_, _, err := svc.Register(context.Background(), "user@example.com", "validpass123", nil, nil)
	if !errors.Is(err, repository.ErrUserAlreadyExists) {
		t.Fatalf("got err %v, want ErrUserAlreadyExists", err)
	}
}

func TestLogin_Cases(t *testing.T) {
	const validPass = "correctpass123"
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(validPass), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("generate bcrypt hash: %v", err)
	}
	validHash := string(hashBytes)
	activeUserID := uuid.New()
	blockedUserID := uuid.New()

	tests := []struct {
		name           string
		email          string
		pass           string
		users          *mockUserStore
		wantErr        error
		wantLastLogin  bool
		wantTokenIssue bool
	}{
		{
			name:  "unknown user returns invalid credentials",
			email: "nobody@example.com",
			pass:  validPass,
			users: &mockUserStore{
				getByEmailFn: func(ctx context.Context, email string) (*model.User, error) {
					return nil, repository.ErrUserNotFound
				},
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name:  "wrong password returns invalid credentials",
			email: "user@example.com",
			pass:  "wrongpass123",
			users: &mockUserStore{
				getByEmailFn: func(ctx context.Context, email string) (*model.User, error) {
					return &model.User{ID: activeUserID, Email: email, PasswordHash: validHash, Status: model.StatusActive}, nil
				},
			},
			wantErr: ErrInvalidCredentials,
		},
		{
			name:  "blocked user returns user blocked",
			email: "blocked@example.com",
			pass:  validPass,
			users: &mockUserStore{
				getByEmailFn: func(ctx context.Context, email string) (*model.User, error) {
					return &model.User{ID: blockedUserID, Email: email, PasswordHash: validHash, Status: model.StatusBlocked}, nil
				},
			},
			wantErr: shaerrors.ErrUserBlocked,
		},
		{
			name:  "valid login updates last login and issues tokens",
			email: "  USER@example.com ",
			pass:  validPass,
			users: &mockUserStore{
				getByEmailFn: func(ctx context.Context, email string) (*model.User, error) {
					if email != "user@example.com" {
						t.Errorf("expected normalized email, got %q", email)
					}
					return &model.User{ID: activeUserID, Email: email, PasswordHash: validHash, Status: model.StatusActive, Role: model.RoleUser}, nil
				},
			},
			wantLastLogin:  true,
			wantTokenIssue: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var updatedID uuid.UUID
			tt.users.updateLastLoginFn = func(ctx context.Context, id uuid.UUID, loggedInAt time.Time) error {
				updatedID = id
				return nil
			}

			tokenCreated := false
			tokens := &mockRefreshTokenStore{
				createFn: func(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
					tokenCreated = true
					return &model.RefreshToken{ID: uuid.New(), UserID: userID, TokenHash: tokenHash, ExpiresAt: expiresAt}, nil
				},
			}

			svc := newTestAuthService(t, tt.users, tokens, &mockRegistrationStore{})
			user, pair, err := svc.Login(context.Background(), tt.email, tt.pass)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got err %v, want %v", err, tt.wantErr)
				}
				if tokenCreated {
					t.Fatal("refresh token must not be created on failed login")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if tt.wantLastLogin && updatedID != activeUserID {
				t.Errorf("UpdateLastLogin called with %v, want %v", updatedID, activeUserID)
			}
			if user.LastLoginAt == nil {
				t.Error("expected user.LastLoginAt to be populated")
			}
			if tt.wantTokenIssue && (!tokenCreated || pair == nil || pair.AccessToken == "" || pair.RefreshToken == "") {
				t.Fatal("expected token pair to be created and returned")
			}
		})
	}
}

func TestRefresh_ReuseRevokesAllTokens(t *testing.T) {
	userID := uuid.New()
	revokedAt := time.Now().UTC().Add(-10 * time.Minute)
	var revokedAllForUser uuid.UUID

	tokens := &mockRefreshTokenStore{
		getByHashFn: func(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
			return &model.RefreshToken{
				ID:        uuid.New(),
				UserID:    userID,
				TokenHash: tokenHash,
				ExpiresAt: time.Now().UTC().Add(time.Hour),
				RevokedAt: &revokedAt,
			}, nil
		},
		revokeAllByUserFn: func(ctx context.Context, uid uuid.UUID, at time.Time) error {
			revokedAllForUser = uid
			return nil
		},
	}

	svc := newTestAuthService(t, &mockUserStore{}, tokens, &mockRegistrationStore{})
	_, err := svc.Refresh(context.Background(), "reused-token")

	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("got err %v, want ErrInvalidToken", err)
	}
	if revokedAllForUser != userID {
		t.Errorf("RevokeAllByUserID called for %v, want %v", revokedAllForUser, userID)
	}
}

func TestRefresh_RotatesToken(t *testing.T) {
	userID := uuid.New()
	const oldRaw = "old-refresh-token"

	var rotatedOldHash, rotatedNewHash string
	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Email: "user@example.com", Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	}
	tokens := &mockRefreshTokenStore{
		getByHashFn: func(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
			return &model.RefreshToken{
				ID:        uuid.New(),
				UserID:    userID,
				TokenHash: tokenHash,
				ExpiresAt: time.Now().UTC().Add(time.Hour),
			}, nil
		},
		rotateFn: func(
			ctx context.Context,
			oldTokenHash string,
			uid uuid.UUID,
			newTokenHash string,
			now time.Time,
			expiresAt time.Time,
		) (*model.RefreshToken, error) {
			rotatedOldHash = oldTokenHash
			rotatedNewHash = newTokenHash
			return &model.RefreshToken{ID: uuid.New(), UserID: uid, TokenHash: newTokenHash, ExpiresAt: expiresAt}, nil
		},
	}

	svc := newTestAuthService(t, users, tokens, &mockRegistrationStore{})
	pair, err := svc.Refresh(context.Background(), oldRaw)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if rotatedOldHash != svc.HashRefreshToken(oldRaw) {
		t.Error("old token hash mismatch in Rotate")
	}
	if rotatedNewHash == "" || rotatedNewHash == rotatedOldHash {
		t.Error("expected new distinct refresh token hash")
	}
	if svc.HashRefreshToken(pair.RefreshToken) != rotatedNewHash {
		t.Error("returned raw refresh token does not match rotated hash")
	}
	if pair.AccessToken == "" {
		t.Error("expected non-empty access token")
	}
}

func TestLogout(t *testing.T) {
	const raw = "valid-refresh-token"
	var gotHash string

	tokens := &mockRefreshTokenStore{
		revokeByHashFn: func(ctx context.Context, tokenHash string, revokedAt time.Time) error {
			gotHash = tokenHash
			return nil
		},
	}

	svc := newTestAuthService(t, &mockUserStore{}, tokens, &mockRegistrationStore{})
	if err := svc.Logout(context.Background(), raw); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if gotHash != svc.HashRefreshToken(raw) {
		t.Errorf("revoked hash: got %q, want %q", gotHash, svc.HashRefreshToken(raw))
	}
}
