package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrTokenNotFound = errors.New("refresh token not found")

const refreshTokenColumns = `
	id, user_id, token_hash, expires_at, revoked_at, created_at
`

func scanRefreshToken(row pgx.Row) (*model.RefreshToken, error) {
	var rt model.RefreshToken
	err := row.Scan(
		&rt.ID,
		&rt.UserID,
		&rt.TokenHash,
		&rt.ExpiresAt,
		&rt.RevokedAt,
		&rt.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

// Refresh Token
type RefreshTokenRepository struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

// Фасад над таблицами регистрации (users, refresh_tokens; позже добавим outbox для user.registered)
type UserRegistrationRepository struct {
	pool *pgxpool.Pool
}

func NewUserRegistrationRepository(pool *pgxpool.Pool) *UserRegistrationRepository {
	return &UserRegistrationRepository{pool: pool}
}

// Refresh Token
func (r *RefreshTokenRepository) Create(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (*model.RefreshToken, error) {
	const query = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING ` + refreshTokenColumns

	rt, err := scanRefreshToken(r.pool.QueryRow(ctx, query, userID, tokenHash, expiresAt))
	if err != nil {
		return nil, fmt.Errorf("create refresh token: %w", err)
	}
	return rt, nil
}

func (r *RefreshTokenRepository) GetByHash(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
	const query = `
		SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`

	rt, err := scanRefreshToken(r.pool.QueryRow(ctx, query, tokenHash))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTokenNotFound
		}
		return nil, fmt.Errorf("get refresh token by hash: %w", err)
	}
	return rt, nil
}

func (r *RefreshTokenRepository) RevokeByHash(ctx context.Context, tokenHash string, revokedAt time.Time) error {
	const query = `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE token_hash = $1 AND revoked_at IS NULL
	`

	cmdTag, err := r.pool.Exec(ctx, query, tokenHash, revokedAt)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrTokenNotFound
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error {
	// В реальности при обнаружении повторного использования отозванного refresh-токена (token reuse)
	// отзывают все активные сессии пользователя. Если активных токенов уже нет (0 строк) — это не ошибка.
	const query = `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE user_id = $1 AND revoked_at IS NULL
	`

	if _, err := r.pool.Exec(ctx, query, userID, revokedAt); err != nil {
		return fmt.Errorf("revoke all refresh tokens: %w", err)
	}
	return nil
}

func (r *RefreshTokenRepository) Rotate(
	ctx context.Context,
	oldTokenHash string,
	userID uuid.UUID,
	newTokenHash string,
	now time.Time,
	expiresAt time.Time,
) (*model.RefreshToken, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Фиксируем единое время now из сервиса вместо NOW() в SQL, чтобы проверка срока жизни
	// в Go и в Postgres опиралась на одну и ту же временную метку (и упрощала unit-тесты)
	const revokeQuery = `
		UPDATE refresh_tokens
		SET revoked_at = $2
		WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > $2
	`
	cmdTag, err := tx.Exec(ctx, revokeQuery, oldTokenHash, now)
	if err != nil {
		return nil, fmt.Errorf("revoke old refresh token: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return nil, ErrTokenNotFound
	}

	const insertQuery = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING ` + refreshTokenColumns

	rt, err := scanRefreshToken(r.pool.QueryRow(ctx, insertQuery, userID, newTokenHash, expiresAt))
	if err != nil {
		return nil, fmt.Errorf("insert new refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return rt, nil
}

// Фасад над таблицами регистрации (users, refresh_tokens; позже добавим outbox для user.registered)
func (r *UserRegistrationRepository) RegisterUserWithToken(
	ctx context.Context,
	email string,
	passwordHash string,
	tokenHash string,
	tokenExpiresAt time.Time,
) (*model.RegistrationResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	const insertUser = `
		INSERT INTO users (email, password_hash)
		VALUES ($1, $2)
		RETURNING ` + userColumns

	user, err := scanUser(tx.QueryRow(ctx, insertUser, email, passwordHash))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	const insertToken = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING ` + refreshTokenColumns

	var rt model.RefreshToken
	if err := tx.QueryRow(ctx, insertToken, user.ID, tokenHash, tokenExpiresAt).Scan(
		&rt.ID,
		&rt.UserID,
		&rt.TokenHash,
		&rt.ExpiresAt,
		&rt.RevokedAt,
		&rt.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("insert refresh token: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &model.RegistrationResult{User: user, Token: &rt}, nil
}
