package repository

import (
	"context"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegistrationUserTxStore interface {
	Create(ctx context.Context, email, passwordHash string) (*model.User, error)
}

type RegistrationTokenTxStore interface {
	Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error)
}

type RegistrationProfileTxStore interface {
	Create(ctx context.Context, userID uuid.UUID, timezone, locale *string) (*model.Profile, error)
}

type RegistrationSettingsTxStore interface {
	Create(ctx context.Context, userID uuid.UUID) (*model.Settings, error)
}

type RegistrationTxScope interface {
	Outbox() messaging.OutboxTxStore
	Users() RegistrationUserTxStore
	RefreshTokens() RegistrationTokenTxStore
	Profiles() RegistrationProfileTxStore
	Settings() RegistrationSettingsTxStore
}

type registrationTxScope struct {
	tx pgx.Tx
}

func (s *registrationTxScope) Outbox() messaging.OutboxTxStore {
	return messaging.NewOutboxTxRepository(s.tx)
}

func (s *registrationTxScope) Users() RegistrationUserTxStore {
	return &userTxRepository{tx: s.tx}
}

func (s *registrationTxScope) RefreshTokens() RegistrationTokenTxStore {
	return &refreshTokenTxRepository{tx: s.tx}
}

func (s *registrationTxScope) Profiles() RegistrationProfileTxStore {
	return &profileTxRepository{tx: s.tx}
}

func (s *registrationTxScope) Settings() RegistrationSettingsTxStore {
	return &settingsTxRepository{tx: s.tx}
}

func NewRegistrationUnitOfWork(pool *pgxpool.Pool) db.Transactor[RegistrationTxScope] {
	return db.NewUnitOfWork[RegistrationTxScope](pool, func(tx pgx.Tx) RegistrationTxScope {
		return &registrationTxScope{tx: tx}
	})
}
