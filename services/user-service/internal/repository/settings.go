package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSettingsNotFound = errors.New("settings not found")
	ErrNoSettingsFields = errors.New("no settings fields to update")
)

const settingsColumns = `
	id,
	user_id,
	notifications_enabled,
	notification_channels,
	telegram_chat_id,
	dnd_enabled,
	dnd_start_minutes,
	dnd_end_minutes,
	ritual_morning_minutes,
	ritual_evening_minutes,
	ritual_weekly_day,
	units,
	privacy,
	created_at,
	updated_at
`

type UpdateSettingsParams struct {
	NotificationsEnabled db.Optional[bool]
	NotificationChannels db.Optional[model.NotificationChannels]
	TelegramChatID       db.Optional[string]
	DNDEnabled           db.Optional[bool]
	DNDStartMinutes      db.Optional[int16]
	DNDEndMinutes        db.Optional[int16]
	RitualMorningMinutes db.Optional[int16]
	RitualEveningMinutes db.Optional[int16]
	RitualWeeklyDay      db.Optional[int16]
	Units                db.Optional[model.SettingsUnits]
	Privacy              db.Optional[model.SettingsPrivacy]
}

func scanSettings(row pgx.Row) (*model.Settings, error) {
	var settings model.Settings
	err := row.Scan(
		&settings.ID,
		&settings.UserID,
		&settings.NotificationsEnabled,
		&settings.NotificationChannels,
		&settings.TelegramChatID,
		&settings.DNDEnabled,
		&settings.DNDStartMinutes,
		&settings.DNDEndMinutes,
		&settings.RitualMorningMinutes,
		&settings.RitualEveningMinutes,
		&settings.RitualWeeklyDay,
		&settings.Units,
		&settings.Privacy,
		&settings.CreatedAt,
		&settings.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

type SettingsRepository struct {
	pool *pgxpool.Pool
}

func NewSettingsRepository(pool *pgxpool.Pool) *SettingsRepository {
	return &SettingsRepository{pool: pool}
}

func (r *SettingsRepository) GetByUserID(ctx context.Context, userID uuid.UUID) (*model.Settings, error) {
	const query = `
		SELECT ` + settingsColumns + `
		FROM settings
		WHERE user_id = $1
	`
	settings, err := scanSettings(r.pool.QueryRow(ctx, query, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSettingsNotFound
		}
		return nil, fmt.Errorf("get settings by user id: %w", err)
	}
	return settings, nil
}

func (r *SettingsRepository) UpdateByUserID(ctx context.Context, userID uuid.UUID, params UpdateSettingsParams) (*model.Settings, error) {
	b := db.NewUpdateBuilder()

	b.AddPtr("notifications_enabled", params.NotificationsEnabled.Set, params.NotificationsEnabled.Value)
	if err := b.AddJSON("notification_channels", params.NotificationChannels.Set, params.NotificationChannels.Value); err != nil {
		return nil, err
	}
	b.AddPtr("telegram_chat_id", params.TelegramChatID.Set, params.TelegramChatID.Value)
	b.AddPtr("dnd_enabled", params.DNDEnabled.Set, params.DNDEnabled.Value)
	b.AddPtr("dnd_start_minutes", params.DNDStartMinutes.Set, params.DNDStartMinutes.Value)
	b.AddPtr("dnd_end_minutes", params.DNDEndMinutes.Set, params.DNDEndMinutes.Value)
	b.AddPtr("ritual_morning_minutes", params.RitualMorningMinutes.Set, params.RitualMorningMinutes.Value)
	b.AddPtr("ritual_evening_minutes", params.RitualEveningMinutes.Set, params.RitualEveningMinutes.Value)
	b.AddPtr("ritual_weekly_day", params.RitualWeeklyDay.Set, params.RitualWeeklyDay.Value)
	b.AddPtr("units", params.Units.Set, params.Units.Value)
	b.AddPtr("privacy", params.Privacy.Set, params.Privacy.Value)

	setClause, args := b.Build()
	if setClause == "" {
		return nil, ErrNoSettingsFields
	}

	setClause += ", updated_at = NOW()"
	args = append(args, userID)
	whereIdx := b.NextArgIndex()

	query := fmt.Sprintf(
		"UPDATE settings SET %s WHERE user_id = $%d RETURNING %s",
		setClause, whereIdx, settingsColumns,
	)

	settings, err := scanSettings(r.pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSettingsNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" {
			return nil, fmt.Errorf("settings constraint violation: %w", err)
		}
		return nil, fmt.Errorf("update settings by user id: %w", err)
	}

	return settings, nil
}

// ==========================

type settingsTxRepository struct {
	tx pgx.Tx
}

func (r *settingsTxRepository) Create(ctx context.Context, userID uuid.UUID) (*model.Settings, error) {
	const query = `INSERT INTO settings (user_id) VALUES ($1) RETURNING ` + settingsColumns
	return scanSettings(r.tx.QueryRow(ctx, query, userID))
}
