package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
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
	NotificationsEnabled repository.Optional[bool]
	NotificationChannels repository.Optional[model.NotificationChannels]
	TelegramChatID       repository.Optional[string]
	DNDEnabled           repository.Optional[bool]
	DNDStartMinutes      repository.Optional[int16]
	DNDEndMinutes        repository.Optional[int16]
	RitualMorningMinutes repository.Optional[int16]
	RitualEveningMinutes repository.Optional[int16]
	RitualWeeklyDay      repository.Optional[int16]
	Units                repository.Optional[model.SettingsUnits]
	Privacy              repository.Optional[model.SettingsPrivacy]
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

	if s.users != nil {
		user, err := s.users.GetByID(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("get user for settings: %w", err)
		}
		if !isUserAllowed(user) {
			return nil, shaerrors.ErrUserBlocked
		}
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

	if s.users != nil {
		user, err := s.users.GetByID(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("get user for settings update: %w", err)
		}
		if !isUserAllowed(user) {
			return nil, shaerrors.ErrUserBlocked
		}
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

func normalizeAndValidateUpdateSettings(params UpdateSettingsParams) (repository.UpdateSettingsParams, error) {
	var out repository.UpdateSettingsParams
	hasAny := false

	out.NotificationsEnabled = params.NotificationsEnabled
	if params.NotificationsEnabled.Set {
		hasAny = true
		if params.NotificationsEnabled.Value == nil {
			return out, fmt.Errorf("%w: notifications_enabled cannot be null", ErrInvalidSettingsInput)
		}
	}
	out.NotificationChannels = params.NotificationChannels
	if params.NotificationChannels.Set {
		hasAny = true
		if params.NotificationChannels.Value == nil {
			return out, fmt.Errorf("%w: notification_channels cannot be null", ErrInvalidSettingsInput)
		}
	}
	if params.TelegramChatID.Set {
		hasAny = true
		if params.TelegramChatID.Value == nil {
			out.TelegramChatID = repository.Optional[string]{Set: true, Value: nil}
		} else {
			trimmed := strings.TrimSpace(*params.TelegramChatID.Value)
			if trimmed == "" {
				return out, fmt.Errorf("%w: telegram_chat_id cannot be empty", ErrInvalidSettingsInput)
			}
			out.TelegramChatID = repository.Optional[string]{Set: true, Value: &trimmed}
		}
	}
	out.DNDEnabled = params.DNDEnabled
	if params.DNDEnabled.Set {
		hasAny = true
		if params.DNDEnabled.Value == nil {
			return out, fmt.Errorf("%w: dnd_enabled cannot be null", ErrInvalidSettingsInput)
		}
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
			out.RitualWeeklyDay = repository.Optional[int16]{Set: true, Value: nil}
		} else {
			day := *params.RitualWeeklyDay.Value
			if day < 1 || day > 7 {
				return out, fmt.Errorf("%w: ritual_weekly_day must be between 1 and 7", ErrInvalidSettingsInput)
			}
			out.RitualWeeklyDay = repository.Optional[int16]{Set: true, Value: &day}
		}
	}
	if params.Units.Set {
		hasAny = true
		if params.Units.Value == nil {
			return out, fmt.Errorf("%w: units cannot be null", ErrInvalidSettingsInput)
		}
		switch *params.Units.Value {
		case model.SettingsUnitsMetric, model.SettingsUnitsImperial:
			v := *params.Units.Value
			out.Units = repository.Optional[model.SettingsUnits]{Set: true, Value: &v}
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
			v := *params.Privacy.Value
			out.Privacy = repository.Optional[model.SettingsPrivacy]{Set: true, Value: &v}
		default:
			return out, fmt.Errorf("%w: invalid privacy value", ErrInvalidSettingsInput)
		}
	}
	if !hasAny {
		return out, ErrEmptySettingsUpdate
	}
	return out, nil
}

func normalizeMinutesOpt(
	opt repository.Optional[int16],
	fieldName string,
	hasAny *bool,
) (repository.Optional[int16], error) {
	if !opt.Set {
		return repository.Optional[int16]{}, nil
	}
	*hasAny = true

	if opt.Value == nil {
		return repository.Optional[int16]{Set: true, Value: nil}, nil
	}

	val := *opt.Value
	if val < 0 || val > 1439 {
		return repository.Optional[int16]{}, fmt.Errorf("%w: %s must be between 0 and 1439", ErrInvalidSettingsInput, fieldName)
	}

	return repository.Optional[int16]{Set: true, Value: &val}, nil
}
