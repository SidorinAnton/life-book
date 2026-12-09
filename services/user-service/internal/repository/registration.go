package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Фасад над двумя таблицами (users, refresh_tokens)
type UserRegistrationRepository struct {
	pool *pgxpool.Pool
}

func NewUserRegistrationRepository(pool *pgxpool.Pool) *UserRegistrationRepository {
	return &UserRegistrationRepository{pool: pool}
}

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
		RETURNING id, email, password_hash, created_at, updated_at
	`
	var user model.User
	if err := tx.QueryRow(ctx, insertUser, email, passwordHash).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserAlreadyExists
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	const insertToken = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, token_hash, expires_at, revoked_at, created_at
	`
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

	return &model.RegistrationResult{User: &user, Token: &rt}, nil
}
