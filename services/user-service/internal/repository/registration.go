package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/messaging"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultProfileTimezone = "Europe/Moscow"
	defaultProfileLocale   = "ru"
)

// OutboxRecordBuilder собирает OutboxRecord для конкретного пользователя.
type OutboxRecordBuilder func(user *model.User) (messaging.OutboxRecord, error)

// UserRegistrationRepository координирует атомарное создание пользователя,
// стартового профиля, refresh-токена и события в outbox в одной транзакции.
type UserRegistrationRepository struct {
	pool   *pgxpool.Pool
	outbox *OutboxRepository
}

func NewUserRegistrationRepository(pool *pgxpool.Pool, outbox *OutboxRepository) *UserRegistrationRepository {
	return &UserRegistrationRepository{pool: pool, outbox: outbox}
}

type CreateRegistrationParams struct {
	Email          string
	PasswordHash   string
	Timezone       *string
	Locale         *string
	TokenHash      string
	TokenExpiresAt time.Time
}

func (r *UserRegistrationRepository) RegisterUserWithToken(
	ctx context.Context,
	params CreateRegistrationParams,
	buildOutbox OutboxRecordBuilder,
) (*model.RegistrationResult, error) {
	if r.outbox == nil {
		return nil, errors.New("registration: outbox repository is required")
	}
	if buildOutbox == nil {
		return nil, errors.New("registration: outbox record builder is required")
	}

	type regResult struct {
		user     *model.User
		token    *model.RefreshToken
		profile  *model.Profile
		settings *model.Settings
	}

	result, err := db.WithTx(ctx, r.pool, func(tx pgx.Tx) (regResult, error) {
		var res regResult
		var err error

		// 1. Создаём пользователя
		const insertUser = `
			INSERT INTO users (email, password_hash)
			VALUES ($1, $2)
			RETURNING ` + userColumns
		res.user, err = scanUser(tx.QueryRow(ctx, insertUser, params.Email, params.PasswordHash))
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return res, ErrUserAlreadyExists
			}
			return res, fmt.Errorf("insert user: %w", err)
		}

		// 2. Создаём refresh-токен
		const insertToken = `
			INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
			VALUES ($1, $2, $3)
			RETURNING ` + refreshTokenColumns
		res.token, err = scanRefreshToken(tx.QueryRow(ctx, insertToken, res.user.ID, params.TokenHash, params.TokenExpiresAt))
		if err != nil {
			return res, fmt.Errorf("insert refresh token: %w", err)
		}

		// 3. Создаём стартовый профиль 1:1 с пользователем.
		const insertProfile = `
		INSERT INTO profiles (user_id, timezone, locale)
		VALUES ($1, $2, $3)
		RETURNING ` + profileColumns
		timezone := defaultProfileTimezone
		if params.Timezone != nil && strings.TrimSpace(*params.Timezone) != "" {
			timezone = strings.TrimSpace(*params.Timezone)
		}
		locale := defaultProfileLocale
		if params.Locale != nil && strings.TrimSpace(*params.Locale) != "" {
			locale = strings.TrimSpace(*params.Locale)
		}
		res.profile, err = scanProfile(tx.QueryRow(ctx, insertProfile, res.user.ID, timezone, locale))
		if err != nil {
			return res, fmt.Errorf("insert profile: %w", err)
		}

		// 4. Создаём стартовые настройки 1:1 с пользователем.
		const insertSettings = `INSERT INTO settings (user_id) VALUES ($1) RETURNING ` + settingsColumns
		res.settings, err = scanSettings(tx.QueryRow(ctx, insertSettings, res.user.ID))
		if err != nil {
			return res, fmt.Errorf("insert settings: %w", err)
		}

		// 5. Outbox: собираем событие (callback знает про protobuf и user.registered)
		//    и пишем в outbox. res.user.ID уже есть.
		rec, err := buildOutbox(res.user)
		if err != nil {
			return res, fmt.Errorf("build outbox record: %w", err)
		}
		if err := r.outbox.Enqueue(ctx, tx, rec); err != nil {
			return res, fmt.Errorf("enqueue outbox: %w", err)
		}
		return res, nil
	})

	if err != nil {
		return nil, err
	}

	return &model.RegistrationResult{
		User:     result.user,
		Token:    result.token,
		Profile:  result.profile,
		Settings: result.settings,
	}, nil
}
