package service

import (
	"context"
	"errors"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/messaging"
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

// ======================== Registration UoW ========================

type mockRegistrationUoW struct {
	doFn func(ctx context.Context, fn func(ctx context.Context, scope repository.RegistrationTxScope) error) error
}

func (u *mockRegistrationUoW) Do(ctx context.Context, fn func(ctx context.Context, scope repository.RegistrationTxScope) error) error {
	if u.doFn == nil {
		return errors.New("unexpected RegistrationUoW.Do call")
	}
	return u.doFn(ctx, fn)
}

type mockRegistrationScope struct {
	outbox        messaging.OutboxTxStore
	users         repository.RegistrationUserTxStore
	refreshTokens repository.RegistrationTokenTxStore
	profiles      repository.RegistrationProfileTxStore
	settings      repository.RegistrationSettingsTxStore
}

func (s *mockRegistrationScope) Outbox() messaging.OutboxTxStore           { return s.outbox }
func (s *mockRegistrationScope) Users() repository.RegistrationUserTxStore { return s.users }
func (s *mockRegistrationScope) RefreshTokens() repository.RegistrationTokenTxStore {
	return s.refreshTokens
}
func (s *mockRegistrationScope) Profiles() repository.RegistrationProfileTxStore  { return s.profiles }
func (s *mockRegistrationScope) Settings() repository.RegistrationSettingsTxStore { return s.settings }

type mockRegUserTxStore struct {
	createFn func(ctx context.Context, email, passwordHash string) (*model.User, error)
}

func (m *mockRegUserTxStore) Create(ctx context.Context, email, passwordHash string) (*model.User, error) {
	return m.createFn(ctx, email, passwordHash)
}

type mockRegTokenTxStore struct {
	createFn func(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error)
}

func (m *mockRegTokenTxStore) Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
	return m.createFn(ctx, userID, tokenHash, expiresAt)
}

type mockRegProfileTxStore struct {
	createFn func(ctx context.Context, userID uuid.UUID, timezone, locale *string) (*model.Profile, error)
}

func (m *mockRegProfileTxStore) Create(ctx context.Context, userID uuid.UUID, timezone, locale *string) (*model.Profile, error) {
	return m.createFn(ctx, userID, timezone, locale)
}

type mockRegSettingsTxStore struct {
	createFn func(ctx context.Context, userID uuid.UUID) (*model.Settings, error)
}

func (m *mockRegSettingsTxStore) Create(ctx context.Context, userID uuid.UUID) (*model.Settings, error) {
	return m.createFn(ctx, userID)
}

type mockOutboxTxStore struct {
	enqueueFn func(ctx context.Context, rec messaging.OutboxRecord) error
}

func (m *mockOutboxTxStore) Enqueue(ctx context.Context, rec messaging.OutboxRecord) error {
	return m.enqueueFn(ctx, rec)
}
