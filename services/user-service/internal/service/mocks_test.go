package service

import (
	"context"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/google/uuid"
)

// В реальности для генерации моков по интерфейсам используют mockgen или mockery,
// чтобы руками не поддерживать заглушки при изменении сигнатур.
// ======================== User ========================

type mockUserStore struct {
	getByEmailFn      func(ctx context.Context, email string) (*model.User, error)
	getByIDFn         func(ctx context.Context, id uuid.UUID) (*model.User, error)
	updateLastLoginFn func(ctx context.Context, id uuid.UUID, loggedInAt time.Time) error
}

func (m *mockUserStore) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	if m.getByEmailFn == nil {
		return nil, ErrInvalidCredentials
	}
	return m.getByEmailFn(ctx, email)
}

func (m *mockUserStore) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	if m.getByIDFn == nil {
		return nil, ErrInvalidToken
	}
	return m.getByIDFn(ctx, id)
}

func (m *mockUserStore) UpdateLastLogin(ctx context.Context, id uuid.UUID, loggedInAt time.Time) error {
	if m.updateLastLoginFn == nil {
		return nil
	}
	return m.updateLastLoginFn(ctx, id, loggedInAt)
}

// ======================== Refresh token ========================

type mockRefreshTokenStore struct {
	createFn          func(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error)
	getByHashFn       func(ctx context.Context, tokenHash string) (*model.RefreshToken, error)
	revokeByHashFn    func(ctx context.Context, tokenHash string, revokedAt time.Time) error
	revokeAllByUserFn func(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error
	rotateFn          func(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, now time.Time, expiresAt time.Time) (*model.RefreshToken, error)
}

func (m *mockRefreshTokenStore) Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
	if m.createFn == nil {
		return &model.RefreshToken{ID: uuid.New(), UserID: userID, TokenHash: tokenHash, ExpiresAt: expiresAt}, nil
	}
	return m.createFn(ctx, userID, tokenHash, expiresAt)
}

func (m *mockRefreshTokenStore) GetByHash(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
	if m.getByHashFn == nil {
		return nil, ErrInvalidToken
	}
	return m.getByHashFn(ctx, tokenHash)
}

func (m *mockRefreshTokenStore) RevokeByHash(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	if m.revokeByHashFn == nil {
		return nil
	}
	return m.revokeByHashFn(ctx, tokenHash, revokedAt)
}

func (m *mockRefreshTokenStore) RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error {
	if m.revokeAllByUserFn == nil {
		return nil
	}
	return m.revokeAllByUserFn(ctx, userID, revokedAt)
}

func (m *mockRefreshTokenStore) Rotate(
	ctx context.Context,
	oldTokenHash string,
	userID uuid.UUID,
	newTokenHash string,
	now time.Time,
	expiresAt time.Time,
) (*model.RefreshToken, error) {
	if m.rotateFn == nil {
		return &model.RefreshToken{ID: uuid.New(), UserID: userID, TokenHash: newTokenHash, ExpiresAt: expiresAt}, nil
	}
	return m.rotateFn(ctx, oldTokenHash, userID, newTokenHash, now, expiresAt)
}

// ======================== Registration ========================

type mockRegistrationStore struct {
	registerFn func(
		ctx context.Context,
		params repository.CreateRegistrationParams,
		buildOutbox repository.OutboxRecordBuilder,
	) (*model.RegistrationResult, error)
}

func (m *mockRegistrationStore) RegisterUserWithToken(
	ctx context.Context,
	params repository.CreateRegistrationParams,
	buildOutbox repository.OutboxRecordBuilder,
) (*model.RegistrationResult, error) {
	if m.registerFn == nil {
		return &model.RegistrationResult{
			User:    &model.User{ID: uuid.New(), Email: params.Email, Role: model.RoleUser, Status: model.StatusActive},
			Token:   &model.RefreshToken{ID: uuid.New()},
			Profile: &model.Profile{ID: uuid.New()},
		}, nil
	}
	return m.registerFn(ctx, params, buildOutbox)
}
