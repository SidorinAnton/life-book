package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/google/uuid"
)

func TestRefreshTokenRepository_CreateAndGetByHash(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	userID := createTestUser(t, ctx, "token-owner@example.com")
	repo := NewRefreshTokenRepository(testPool)

	expiresAt := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Microsecond)
	created, err := repo.Create(ctx, userID, "hash-token-1", expiresAt)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("expected non-nil refresh token ID")
	}
	if created.UserID != userID {
		t.Errorf("user ID: got %v, want %v", created.UserID, userID)
	}
	if created.TokenHash != "hash-token-1" {
		t.Errorf("token hash: got %q, want %q", created.TokenHash, "hash-token-1")
	}
	if created.RevokedAt != nil {
		t.Errorf("expected RevokedAt to be nil, got %v", created.RevokedAt)
	}

	got, err := repo.GetByHash(ctx, "hash-token-1")
	if err != nil {
		t.Fatalf("GetByHash failed: %v", err)
	}
	if got.ID != created.ID {
		t.Errorf("got token ID %v, want %v", got.ID, created.ID)
	}
	if !got.ExpiresAt.UTC().Equal(expiresAt) {
		t.Errorf("ExpiresAt: got %v, want %v", got.ExpiresAt.UTC(), expiresAt)
	}

	if _, err := repo.GetByHash(ctx, "unknown-hash"); !errors.Is(err, ErrTokenNotFound) {
		t.Errorf("GetByHash unknown: got err %v, want %v", err, ErrTokenNotFound)
	}
}

func TestRefreshTokenRepository_RevokeByHash(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	userID := createTestUser(t, ctx, "revoke-one@example.com")
	repo := NewRefreshTokenRepository(testPool)

	expiresAt := time.Now().UTC().Add(time.Hour)
	if _, err := repo.Create(ctx, userID, "hash-to-revoke", expiresAt); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	revokedAt := time.Now().UTC().Truncate(time.Microsecond)
	if err := repo.RevokeByHash(ctx, "hash-to-revoke", revokedAt); err != nil {
		t.Fatalf("RevokeByHash failed: %v", err)
	}

	got, err := repo.GetByHash(ctx, "hash-to-revoke")
	if err != nil {
		t.Fatalf("GetByHash after revoke: %v", err)
	}
	if got.RevokedAt == nil || !got.RevokedAt.UTC().Equal(revokedAt) {
		t.Fatalf("RevokedAt: got %v, want %v", got.RevokedAt, revokedAt)
	}

	// Повторный отзыв уже отозванного токена не должен затронуть ни одной строки.
	if err := repo.RevokeByHash(ctx, "hash-to-revoke", revokedAt.Add(time.Minute)); !errors.Is(err, ErrTokenNotFound) {
		t.Errorf("second RevokeByHash: got err %v, want %v", err, ErrTokenNotFound)
	}
}

func TestRefreshTokenRepository_RevokeAllByUserID(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	user1 := createTestUser(t, ctx, "user1@example.com")
	user2 := createTestUser(t, ctx, "user2@example.com")
	repo := NewRefreshTokenRepository(testPool)

	exp := time.Now().UTC().Add(time.Hour)
	if _, err := repo.Create(ctx, user1, "u1-hash-1", exp); err != nil {
		t.Fatalf("create u1 token 1: %v", err)
	}
	if _, err := repo.Create(ctx, user1, "u1-hash-2", exp); err != nil {
		t.Fatalf("create u1 token 2: %v", err)
	}
	if _, err := repo.Create(ctx, user2, "u2-hash-1", exp); err != nil {
		t.Fatalf("create u2 token 1: %v", err)
	}

	revokedAt := time.Now().UTC().Truncate(time.Microsecond)
	if err := repo.RevokeAllByUserID(ctx, user1, revokedAt); err != nil {
		t.Fatalf("RevokeAllByUserID failed: %v", err)
	}

	for _, h := range []string{"u1-hash-1", "u1-hash-2"} {
		tok, err := repo.GetByHash(ctx, h)
		if err != nil {
			t.Fatalf("GetByHash(%s): %v", h, err)
		}
		if tok.RevokedAt == nil {
			t.Errorf("expected token %s to be revoked", h)
		}
	}

	// Токен другого пользователя должен остаться активным.
	u2Tok, err := repo.GetByHash(ctx, "u2-hash-1")
	if err != nil {
		t.Fatalf("GetByHash(u2-hash-1): %v", err)
	}
	if u2Tok.RevokedAt != nil {
		t.Error("expected token of another user not to be revoked")
	}
}

func TestRefreshTokenRepository_Rotate(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	userID := createTestUser(t, ctx, "rotate@example.com")
	repo := NewRefreshTokenRepository(testPool)

	now := time.Now().UTC().Truncate(time.Microsecond)
	oldExp := now.Add(time.Hour)
	if _, err := repo.Create(ctx, userID, "old-hash", oldExp); err != nil {
		t.Fatalf("create old token: %v", err)
	}

	newExp := now.Add(7 * 24 * time.Hour).Truncate(time.Microsecond)
	rotated, err := repo.Rotate(ctx, "old-hash", userID, "new-hash", now, newExp)
	if err != nil {
		t.Fatalf("Rotate failed: %v", err)
	}
	if rotated.TokenHash != "new-hash" {
		t.Errorf("rotated hash: got %q, want %q", rotated.TokenHash, "new-hash")
	}

	oldTok, err := repo.GetByHash(ctx, "old-hash")
	if err != nil {
		t.Fatalf("GetByHash(old-hash): %v", err)
	}
	if oldTok.RevokedAt == nil || !oldTok.RevokedAt.UTC().Equal(now) {
		t.Errorf("old token RevokedAt: got %v, want %v", oldTok.RevokedAt, now)
	}

	// Повторная ротация того же old-hash должна вернуть ErrTokenNotFound.
	if _, err := repo.Rotate(ctx, "old-hash", userID, "another-hash", now.Add(time.Second), newExp); !errors.Is(err, ErrTokenNotFound) {
		t.Errorf("rotate already revoked token: got err %v, want %v", err, ErrTokenNotFound)
	}

	// Протухший токен (expires_at <= now) ротироваться не должен.
	expiredAt := now.Add(-time.Minute)
	if _, err := repo.Create(ctx, userID, "expired-hash", expiredAt); err != nil {
		t.Fatalf("create expired token: %v", err)
	}
	if _, err := repo.Rotate(ctx, "expired-hash", userID, "after-expired-hash", now, newExp); !errors.Is(err, ErrTokenNotFound) {
		t.Errorf("rotate expired token: got err %v, want %v", err, ErrTokenNotFound)
	}
}


// ===== UserRegistrationRepository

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

	res, err := regRepo.RegisterUserWithToken(ctx, email, passHash, tokenHash, expiresAt)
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
	if _, err := regRepo.RegisterUserWithToken(ctx, email, "$2a$04$hash1", "first-token-hash", expiresAt); err != nil {
		t.Fatalf("first registration failed: %v", err)
	}

	// Вторая регистрация с тем же email должна упасть с ErrUserAlreadyExists и откатить транзакцию,
	// поэтому второй refresh-токен не должен появиться в БД.
	const secondTokenHash = "second-token-hash-should-not-exist"
	_, err := regRepo.RegisterUserWithToken(ctx, email, "$2a$04$hash2", secondTokenHash, expiresAt)
	if !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("duplicate registration: got err %v, want %v", err, ErrUserAlreadyExists)
	}

	_, err = tokenRepo.GetByHash(ctx, secondTokenHash)
	if !errors.Is(err, ErrTokenNotFound) {
		t.Errorf("expected rolled back token not to exist in DB, got err: %v", err)
	}
}

