package unit_test

import (
	"context"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/google/uuid"
)

// ---- UserStore ----

type mockUserStore struct {
	getByEmailFn func(ctx context.Context, email string) (*model.User, error)
	getByIDFn    func(ctx context.Context, id uuid.UUID) (*model.User, error)
}

func (m *mockUserStore) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	return m.getByEmailFn(ctx, email)
}
func (m *mockUserStore) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	if m.getByIDFn == nil {
		return nil, nil
	}
	return m.getByIDFn(ctx, id)
}

// ---- RefreshTokenStore ----

type mockRefreshTokenStore struct {
	createFn       func(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error)
	getByHashFn    func(ctx context.Context, tokenHash string) (*model.RefreshToken, error)
	revokeByHashFn func(ctx context.Context, tokenHash string) error
	rotateFn       func(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, expiresAt time.Time) (*model.RefreshToken, error)
}

func (m *mockRefreshTokenStore) Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
	return m.createFn(ctx, userID, tokenHash, expiresAt)
}
func (m *mockRefreshTokenStore) GetByHash(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
	return m.getByHashFn(ctx, tokenHash)
}
func (m *mockRefreshTokenStore) RevokeByHash(ctx context.Context, tokenHash string) error {
	return m.revokeByHashFn(ctx, tokenHash)
}
func (m *mockRefreshTokenStore) Rotate(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
	return m.rotateFn(ctx, oldTokenHash, userID, newTokenHash, expiresAt)
}

// ---- UserRegistrationStore ----

type mockRegistrationStore struct {
	registerFn func(ctx context.Context, email, passwordHash, tokenHash string, tokenExpiresAt time.Time) (*model.RegistrationResult, error)
}

func (m *mockRegistrationStore) RegisterUserWithToken(ctx context.Context, email, passwordHash, tokenHash string, tokenExpiresAt time.Time) (*model.RegistrationResult, error) {
	return m.registerFn(ctx, email, passwordHash, tokenHash, tokenExpiresAt)
}
