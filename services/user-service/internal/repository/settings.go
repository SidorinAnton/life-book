package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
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

// Set=false (поле не передано),
// Set=true & Value=nil (явный null -> сброс в NULL),
// Set=true & Value!=nil (явное значение -> запись нового значения)
type Optional[T any] struct {
	Set   bool
	Value *T
}

type UpdateSettingsParams struct {
	NotificationsEnabled Optional[bool]
	NotificationChannels Optional[model.NotificationChannels]
	TelegramChatID       Optional[string]
	DNDEnabled           Optional[bool]
	DNDStartMinutes      Optional[int16]
	DNDEndMinutes        Optional[int16]
	RitualMorningMinutes Optional[int16]
	RitualEveningMinutes Optional[int16]
	RitualWeeklyDay      Optional[int16]
	Units                Optional[model.SettingsUnits]
	Privacy              Optional[model.SettingsPrivacy]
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
	setClauses := make([]string, 0, 12)
	args := make([]any, 0, 12)
	args = append(args, userID) // $1 всегда user_id в WHERE

	addVal := func(col string, val any) {
		args = append(args, val)
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, len(args)))
	}

	applyOpt := func(col string, opt any) error {
		switch v := opt.(type) {
		case Optional[bool]:
			if !v.Set {
				return nil
			}
			if v.Value == nil {
				setClauses = append(setClauses, fmt.Sprintf("%s = NULL", col))
				return nil
			}
			addVal(col, *v.Value)
		case Optional[string]:
			if !v.Set {
				return nil
			}
			if v.Value == nil {
				setClauses = append(setClauses, fmt.Sprintf("%s = NULL", col))
				return nil
			}
			addVal(col, *v.Value)
		case Optional[int16]:
			if !v.Set {
				return nil
			}
			if v.Value == nil {
				setClauses = append(setClauses, fmt.Sprintf("%s = NULL", col))
				return nil
			}
			addVal(col, *v.Value)
		case Optional[model.SettingsUnits]:
			if !v.Set {
				return nil
			}
			if v.Value == nil {
				setClauses = append(setClauses, fmt.Sprintf("%s = NULL", col))
				return nil
			}
			addVal(col, *v.Value)
		case Optional[model.SettingsPrivacy]:
			if !v.Set {
				return nil
			}
			if v.Value == nil {
				setClauses = append(setClauses, fmt.Sprintf("%s = NULL", col))
				return nil
			}
			addVal(col, *v.Value)
		case Optional[model.NotificationChannels]:
			if !v.Set {
				return nil
			}
			if v.Value == nil {
				setClauses = append(setClauses, fmt.Sprintf("%s = NULL", col))
				return nil
			}
			raw, err := json.Marshal(*v.Value)
			if err != nil {
				return fmt.Errorf("marshal %s: %w", col, err)
			}
			addVal(col, raw)
		}
		return nil
	}

	steps := []struct {
		col string
		opt any
	}{
		{"notifications_enabled", params.NotificationsEnabled},
		{"notification_channels", params.NotificationChannels},
		{"telegram_chat_id", params.TelegramChatID},
		{"dnd_enabled", params.DNDEnabled},
		{"dnd_start_minutes", params.DNDStartMinutes},
		{"dnd_end_minutes", params.DNDEndMinutes},
		{"ritual_morning_minutes", params.RitualMorningMinutes},
		{"ritual_evening_minutes", params.RitualEveningMinutes},
		{"ritual_weekly_day", params.RitualWeeklyDay},
		{"units", params.Units},
		{"privacy", params.Privacy},
	}

	for _, s := range steps {
		if err := applyOpt(s.col, s.opt); err != nil {
			return nil, err
		}
	}

	if len(setClauses) == 0 {
		return nil, ErrNoSettingsFields
	}

	setClauses = append(setClauses, "updated_at = NOW()")

	query := fmt.Sprintf(
		"UPDATE settings SET %s WHERE user_id = $1 RETURNING %s",
		strings.Join(setClauses, ", "),
		settingsColumns,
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
