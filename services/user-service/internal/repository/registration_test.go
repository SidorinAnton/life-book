package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/google/uuid"
)

func TestUserRegistrationRepository_RegisterUserWithToken_Success(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	regRepo := NewUserRegistrationRepository(testPool)
	userRepo := NewUserRepository(testPool)
	tokenRepo := NewRefreshTokenRepository(testPool)

	const email = "newuser@example.com"
	const passHash = "$2a$04$hashedpassword"
	const tokenHash = "initial-refresh-hash"
	expiresAt := time.Now().UTC().Add(7 * 24 * time.Hour).Truncate(time.Microsecond)

	params := CreateRegistrationParams{
		Email:          email,
		PasswordHash:   passHash,
		TokenHash:      tokenHash,
		TokenExpiresAt: expiresAt,
	}

	res, err := regRepo.RegisterUserWithToken(ctx, params)
	if err != nil {
		t.Fatalf("RegisterUserWithToken failed: %v", err)
	}
	if res == nil || res.User == nil || res.Token == nil {
		t.Fatalf("expected non-nil registration result, user, and token; got %+v", res)
	}
	if res.User.ID == uuid.Nil {
		t.Fatal("expected non-nil user ID")
	}
	if res.User.Email != email {
		t.Errorf("user email: got %q, want %q", res.User.Email, email)
	}
	if res.User.Status != model.StatusActive {
		t.Errorf("user status: got %q, want %q", res.User.Status, model.StatusActive)
	}
	if res.Token.UserID != res.User.ID {
		t.Errorf("token UserID: got %v, want %v", res.Token.UserID, res.User.ID)
	}
	if res.Token.TokenHash != tokenHash {
		t.Errorf("token hash: got %q, want %q", res.Token.TokenHash, tokenHash)
	}

	// Проверяем, что обе сущности действительно закоммичены и видны через отдельные репозитории.
	storedUser, err := userRepo.GetByID(ctx, res.User.ID)
	if err != nil {
		t.Fatalf("userRepo.GetByID failed: %v", err)
	}
	if storedUser.Email != email {
		t.Errorf("stored user email: got %q, want %q", storedUser.Email, email)
	}

	storedToken, err := tokenRepo.GetByHash(ctx, tokenHash)
	if err != nil {
		t.Fatalf("tokenRepo.GetByHash failed: %v", err)
	}
	if storedToken.UserID != res.User.ID {
		t.Errorf("stored token UserID: got %v, want %v", storedToken.UserID, res.User.ID)
	}
}

func TestUserRegistrationRepository_RegisterUserWithToken_DuplicateEmailRollsBackTransaction(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	regRepo := NewUserRegistrationRepository(testPool)
	tokenRepo := NewRefreshTokenRepository(testPool)

	const email = "dup@example.com"
	expiresAt := time.Now().UTC().Add(7 * 24 * time.Hour).Truncate(time.Microsecond)

	// Первая регистрация проходит успешно.
	params1 := CreateRegistrationParams{
		Email:          email,
		PasswordHash:   "$2a$04$hash1",
		TokenHash:      "first-token-hash",
		TokenExpiresAt: expiresAt,
	}
	if _, err := regRepo.RegisterUserWithToken(ctx, params1); err != nil {
		t.Fatalf("first registration failed: %v", err)
	}

	// Вторая регистрация с тем же email должна упасть с ErrUserAlreadyExists и откатить транзакцию,
	// поэтому второй refresh-токен не должен появиться в БД.
	params2 := CreateRegistrationParams{
		Email:          email,
		PasswordHash:   "$2a$04$hash2",
		TokenHash:      "second-token-hash-should-not-exist",
		TokenExpiresAt: expiresAt,
	}
	_, err := regRepo.RegisterUserWithToken(ctx, params2)
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("duplicate registration: got err %v, want %v", err, ErrUserAlreadyExists)
	}

	_, err = tokenRepo.GetByHash(ctx, params2.TokenHash)
	if !errors.Is(err, ErrTokenNotFound) {
		t.Errorf("expected rolled back token not to exist in DB, got err: %v", err)
	}
}
