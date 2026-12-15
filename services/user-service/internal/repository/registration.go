package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultProfileTimezone = "Europe/Moscow"
	defaultProfileLocale   = "ru"
)

// Координирует атомарное создание пользователя,
// стартового профиля и refresh-токена в одной транзакции.
// Позже появтися outbox
type UserRegistrationRepository struct {
	pool *pgxpool.Pool
}

func NewUserRegistrationRepository(pool *pgxpool.Pool) *UserRegistrationRepository {
	return &UserRegistrationRepository{pool: pool}
}

type CreateRegistrationParams struct {
	Email          string
	PasswordHash   string
	Timezone       *string
	Locale         *string
	TokenHash      string
	TokenExpiresAt time.Time
}

func (r *UserRegistrationRepository) RegisterUserWithToken(ctx context.Context, params CreateRegistrationParams) (*model.RegistrationResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin registration tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	// 1. Создаём пользователя
	const insertUser = `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING ` + userColumns

	user, err := scanUser(tx.QueryRow(ctx, insertUser, params.Email, params.PasswordHash))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	// 2. Создаём refresh-токен
	const insertToken = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING ` + refreshTokenColumns

	rt, err := scanRefreshToken(tx.QueryRow(ctx, insertToken, user.ID, params.TokenHash, params.TokenExpiresAt))
	if err != nil {
		return nil, fmt.Errorf("insert refresh token: %w", err)
	}

	// 3. Создаём стартовый профиль 1:1 с пользователем.
	// В реальности при разрастании доменов создание профиля можно вынести в отдельный
	// метод/репозиторий, принимающий tx (pgx.Tx)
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

	profile, err := scanProfile(tx.QueryRow(ctx, insertProfile, user.ID, timezone, locale))
	if err != nil {
		return nil, fmt.Errorf("insert profile: %w", err)
	}

	// 4. Создаём стартовые настройки  1:1 с пользователем.
	const insertSettings = `INSERT INTO settings (user_id) VALUES ($1) RETURNING ` + settingsColumns
	settings, err := scanSettings(tx.QueryRow(ctx, insertSettings, user.ID))
	if err != nil {
		return nil, fmt.Errorf("insert settings: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit registration tx: %w", err)
	}

	return &model.RegistrationResult{
		User:     user,
		Token:    rt,
		Profile:  profile,
		Settings: settings,
	}, nil
}
