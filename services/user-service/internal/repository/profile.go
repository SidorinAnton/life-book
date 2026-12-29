package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProfileNotFound = errors.New("profile not found")
	ErrNoProfileFields = errors.New("no profile fields to update")
)

const (
	defaultProfileTimezone = "Europe/Moscow"
	defaultProfileLocale   = "ru"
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
	DisplayName     db.Optional[string]
	AvatarURL       db.Optional[string]
	BirthDate       db.Optional[time.Time]
	Sex             db.Optional[model.ProfileSex]
	HeightCM        db.Optional[float64]
	Timezone        db.Optional[string]
	Locale          db.Optional[string]
	DailyKcalTarget db.Optional[int32]
	IdealWeightKG   db.Optional[float64]
	ActivityLevel   db.Optional[model.ProfileActivityLevel]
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

func (r *ProfileRepository) UpdateByUserID(ctx context.Context, userID uuid.UUID, params UpdateProfileParams) (*model.Profile, error) {
	b := db.NewUpdateBuilder()

	b.AddPtr("display_name", params.DisplayName.Set, params.DisplayName.Value)
	b.AddPtr("avatar_url", params.AvatarURL.Set, params.AvatarURL.Value)
	b.AddPtr("birth_date", params.BirthDate.Set, params.BirthDate.Value)
	b.AddPtr("sex", params.Sex.Set, params.Sex.Value)
	b.AddPtr("height_cm", params.HeightCM.Set, params.HeightCM.Value)
	b.AddPtr("timezone", params.Timezone.Set, params.Timezone.Value)
	b.AddPtr("locale", params.Locale.Set, params.Locale.Value)
	b.AddPtr("daily_kcal_target", params.DailyKcalTarget.Set, params.DailyKcalTarget.Value)
	b.AddPtr("ideal_weight_kg", params.IdealWeightKG.Set, params.IdealWeightKG.Value)
	b.AddPtr("activity_level", params.ActivityLevel.Set, params.ActivityLevel.Value)

	setClause, args := b.Build()
	if setClause == "" {
		return nil, ErrNoProfileFields
	}

	// updated_at без аргумента, WHERE user_id = $N -- следующим плейсхолдером.
	setClause += ", updated_at = NOW()"
	args = append(args, userID)
	whereIdx := b.NextArgIndex()

	query := fmt.Sprintf(
		"UPDATE profiles SET %s WHERE user_id = $%d RETURNING %s",
		setClause, whereIdx, profileColumns,
	)

	profile, err := scanProfile(r.pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" {
			return nil, fmt.Errorf("profile constraint violation: %w", err)
		}
		return nil, fmt.Errorf("update profile by user id: %w", err)
	}

	return profile, nil
}

// ==========================

type profileTxRepository struct {
	tx pgx.Tx
}

func (r *profileTxRepository) Create(ctx context.Context, userID uuid.UUID, timezone, locale *string) (*model.Profile, error) {
	const query = `
		INSERT INTO profiles (user_id, timezone, locale)
		VALUES ($1, $2, $3)
		RETURNING ` + profileColumns

	tz := defaultProfileTimezone
	if timezone != nil && strings.TrimSpace(*timezone) != "" {
		tz = strings.TrimSpace(*timezone)
	}
	loc := defaultProfileLocale
	if locale != nil && strings.TrimSpace(*locale) != "" {
		loc = strings.TrimSpace(*locale)
	}
	return scanProfile(r.tx.QueryRow(ctx, query, userID, tz, loc))
}
