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

var (
	ErrProfileNotFound = errors.New("profile not found")
)

const profileColumns = `
	id,
	user_id,
	display_name,
	avatar_url,
	birth_date,
	sex,
	height_cm,
	timezone,
	locale,
	daily_kcal_target,
	ideal_weight_kg,
	activity_level,
	created_at,
	updated_at
`

func scanProfile(row pgx.Row) (*model.Profile, error) {
	var profile model.Profile
	err := row.Scan(
		&profile.ID,
		&profile.UserID,
		&profile.DisplayName,
		&profile.AvatarURL,
		&profile.BirthDate,
		&profile.Sex,
		&profile.HeightCM,
		&profile.Timezone,
		&profile.Locale,
		&profile.DailyKcalTarget,
		&profile.IdealWeightKG,
		&profile.ActivityLevel,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

type UpdateProfileParams struct {
	DisplayName     *string
	AvatarURL       *string
	BirthDate       *time.Time
	Sex             *model.ProfileSex
	HeightCM        *float64
	Timezone        *string
	Locale          *string
	DailyKcalTarget *int32
	IdealWeightKG   *float64
	ActivityLevel   *model.ProfileActivityLevel
}

type ProfileRepository struct {
	pool *pgxpool.Pool
}

func NewProfileRepository(pool *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{pool: pool}
}

func (r *ProfileRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*model.Profile, error) {
	const query = `
		SELECT ` + profileColumns + `
		FROM profiles
		WHERE user_id = $1
	`
	profile, err := scanProfile(r.pool.QueryRow(ctx, query, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, fmt.Errorf("get profile by user id: %w", err)
	}
	return profile, nil
}

// В реальности при частых обновлениях и сложных PATCH-запросах (где нужно отличать
// "не передали поле" от "явно сбросили в NULL") используют динамическую сборку
// SET-выражений или явные patch-структуры / FieldMask
func (r *ProfileRepository) UpdateByUserID(ctx context.Context, userID uuid.UUID, params UpdateProfileParams) (*model.Profile, error) {
	const query = `
		UPDATE profiles
		SET
			display_name = COALESCE($2, display_name),
			avatar_url = COALESCE($3, avatar_url),
			birth_date = COALESCE($4, birth_date),
			sex = COALESCE($5, sex),
			height_cm = COALESCE($6, height_cm),
			timezone = COALESCE($7, timezone),
			locale = COALESCE($8, locale),
			daily_kcal_target = COALESCE($9, daily_kcal_target),
			ideal_weight_kg = COALESCE($10, ideal_weight_kg),
			activity_level = COALESCE($11, activity_level),
			updated_at = NOW()
		WHERE user_id = $1
		RETURNING ` + profileColumns

	profile, err := scanProfile(r.pool.QueryRow(
		ctx,
		query,
		userID,                 // $1
		params.DisplayName,     // $2
		params.AvatarURL,       // $3
		params.BirthDate,       // $4
		params.Sex,             // $5
		params.HeightCM,        // $6
		params.Timezone,        // $7
		params.Locale,          // $8
		params.DailyKcalTarget, // $9
		params.IdealWeightKG,   // $10
		params.ActivityLevel,   // $11
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			// 22000 / 23514 / 22007 и т.п. — ошибки валидации/формата на стороне Postgres
			// (например, нарушение CHECK-ограничений или невалидная дата/число).
			if pgErr.Code == "23514" {
				return nil, fmt.Errorf("profile constraint violation: %w", err)
			}
		}
		return nil, fmt.Errorf("update profile by user id: %w", err)
	}

	return profile, nil
}
