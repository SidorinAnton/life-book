package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
)

var (
	ErrSettingsNotFound     = errors.New("settings not found")
	ErrInvalidSettingsInput = errors.New("invalid settings input")
	ErrEmptySettingsUpdate  = errors.New("empty settings update")
)

type SettingsStore interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*model.Settings, error)
	UpdateByUserID(ctx context.Context, userID uuid.UUID, params repository.UpdateSettingsParams) (*model.Settings, error)
}

type SettingsUserReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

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

type SettingsService struct {
	settings SettingsStore
	users    SettingsUserReader
}

func NewSettingsService(settings SettingsStore, users SettingsUserReader) *SettingsService {
	return &SettingsService{settings: settings, users: users}
}

func (s *SettingsService) GetSettings(ctx context.Context) (*model.Settings, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if err := s.checkUserAllowed(ctx, userID); err != nil {
		return nil, err
	}

	settings, err := s.settings.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrSettingsNotFound) {
			return nil, ErrSettingsNotFound
		}
		return nil, fmt.Errorf("get settings: %w", err)
	}

	return settings, nil
}

func (s *SettingsService) UpdateSettings(ctx context.Context, params UpdateSettingsParams) (*model.Settings, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if err := s.checkUserAllowed(ctx, userID); err != nil {
		return nil, err
	}

	repoParams, err := normalizeAndValidateUpdateSettings(params)
	if err != nil {
		return nil, err
	}

	updated, err := s.settings.UpdateByUserID(ctx, userID, repoParams)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrSettingsNotFound):
			return nil, ErrSettingsNotFound
		case errors.Is(err, repository.ErrNoSettingsFields):
			return nil, ErrEmptySettingsUpdate
		default:
			return nil, fmt.Errorf("update settings: %w", err)
		}
	}

	return updated, nil
}

func (s *SettingsService) checkUserAllowed(ctx context.Context, userID uuid.UUID) error {
	if s.users == nil {
		return nil
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user for settings: %w", err)
	}
	if !isUserAllowed(user) {
		return shaerrors.ErrUserBlocked
	}
	return nil
}

func normalizeAndValidateUpdateSettings(params UpdateSettingsParams) (repository.UpdateSettingsParams, error) {
	var out repository.UpdateSettingsParams
	hasAny := false

	if params.NotificationsEnabled.Set {
		hasAny = true
		out.NotificationsEnabled = params.NotificationsEnabled
	}

	if params.NotificationChannels.Set {
		hasAny = true
		out.NotificationChannels = params.NotificationChannels
	}

	if params.TelegramChatID.Set {
		hasAny = true
		if params.TelegramChatID.Value == nil {
			out.TelegramChatID = db.Null[string]()
		} else {
			trimmed := strings.TrimSpace(*params.TelegramChatID.Value)
			if trimmed == "" {
				return out, fmt.Errorf("%w: telegram_chat_id cannot be empty", ErrInvalidSettingsInput)
			}
			out.TelegramChatID = db.Some(trimmed)
		}
	}

	if params.DNDEnabled.Set {
		hasAny = true
		if params.DNDEnabled.Value == nil {
			return out, fmt.Errorf("%w: dnd_enabled cannot be null", ErrInvalidSettingsInput)
		}
		out.DNDEnabled = params.DNDEnabled
	}

	var err error
	if out.DNDStartMinutes, err = normalizeMinutesOpt(params.DNDStartMinutes, "dnd_start_minutes", &hasAny); err != nil {
		return out, err
	}
	if out.DNDEndMinutes, err = normalizeMinutesOpt(params.DNDEndMinutes, "dnd_end_minutes", &hasAny); err != nil {
		return out, err
	}
	if out.RitualMorningMinutes, err = normalizeMinutesOpt(params.RitualMorningMinutes, "ritual_morning_minutes", &hasAny); err != nil {
		return out, err
	}
	if out.RitualEveningMinutes, err = normalizeMinutesOpt(params.RitualEveningMinutes, "ritual_evening_minutes", &hasAny); err != nil {
		return out, err
	}

	if params.RitualWeeklyDay.Set {
		hasAny = true
		if params.RitualWeeklyDay.Value == nil {
			out.RitualWeeklyDay = db.Null[int16]()
		} else {
			day := *params.RitualWeeklyDay.Value
			if day < 1 || day > 7 {
				return out, fmt.Errorf("%w: ritual_weekly_day must be between 1 and 7", ErrInvalidSettingsInput)
			}
			out.RitualWeeklyDay = db.Some(day)
		}
	}

	if params.Units.Set {
		hasAny = true
		if params.Units.Value == nil {
			return out, fmt.Errorf("%w: units cannot be null", ErrInvalidSettingsInput)
		}
		switch *params.Units.Value {
		case model.SettingsUnitsMetric, model.SettingsUnitsImperial:
			out.Units = params.Units
		default:
			return out, fmt.Errorf("%w: invalid units value", ErrInvalidSettingsInput)
		}
	}

	if params.Privacy.Set {
		hasAny = true
		if params.Privacy.Value == nil {
			return out, fmt.Errorf("%w: privacy cannot be null", ErrInvalidSettingsInput)
		}
		switch *params.Privacy.Value {
		case model.SettingsPrivacyPrivate, model.SettingsPrivacyPublic, model.SettingsPrivacyShared:
			out.Privacy = params.Privacy
		default:
			return out, fmt.Errorf("%w: invalid privacy value", ErrInvalidSettingsInput)
		}
	}

	if !hasAny {
		return out, ErrEmptySettingsUpdate
	}
	return out, nil
}

func normalizeMinutesOpt(opt db.Optional[int16], fieldName string, hasAny *bool) (db.Optional[int16], error) {
	if !opt.Set {
		return db.None[int16](), nil
	}
	*hasAny = true

	if opt.Value == nil {
		return db.Null[int16](), nil
	}

	val := *opt.Value
	if val < 0 || val > 1439 {
		return db.None[int16](), fmt.Errorf("%w: %s must be between 0 and 1439", ErrInvalidSettingsInput, fieldName)
	}

	return db.Some(val), nil
}
