package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type SettingsUnits string

const (
	SettingsUnitsMetric   SettingsUnits = "metric"
	SettingsUnitsImperial SettingsUnits = "imperial"
)

type SettingsPrivacy string

const (
	SettingsPrivacyPrivate SettingsPrivacy = "private"
	SettingsPrivacyPublic  SettingsPrivacy = "public"
	SettingsPrivacyShared  SettingsPrivacy = "shared"
)

// MinutesFromMidnight переводит часы (0..23) и минуты (0..59) в минуты от начала дня (0..1439)
func MinutesFromMidnight(hour, minute int) (int16, error) {
	if hour < 0 || hour > 23 {
		return 0, fmt.Errorf("hour must be between 0 and 23, got %d", hour)
	}
	if minute < 0 || minute > 59 {
		return 0, fmt.Errorf("minute must be between 0 and 59, got %d", minute)
	}
	return int16(hour*60 + minute), nil
}

type NotificationChannels struct {
	Telegram bool `json:"telegram"`
	Push     bool `json:"push"`
	Email    bool `json:"email"`
}

type Settings struct {
	ID                   uuid.UUID            `json:"id"`
	UserID               uuid.UUID            `json:"user_id"`
	NotificationsEnabled bool                 `json:"notifications_enabled"`
	NotificationChannels NotificationChannels `json:"notification_channels"`
	TelegramChatID       *string              `json:"telegram_chat_id,omitempty"`
	DNDEnabled           bool                 `json:"dnd_enabled"`
	DNDStartMinutes      *int16               `json:"dnd_start_minutes,omitempty"`
	DNDEndMinutes        *int16               `json:"dnd_end_minutes,omitempty"`
	RitualMorningMinutes *int16               `json:"ritual_morning_minutes,omitempty"`
	RitualEveningMinutes *int16               `json:"ritual_evening_minutes,omitempty"`
	RitualWeeklyDay      *int16               `json:"ritual_weekly_day,omitempty"`
	Units                SettingsUnits        `json:"units"`
	Privacy              SettingsPrivacy      `json:"privacy"`
	CreatedAt            time.Time            `json:"created_at"`
	UpdatedAt            time.Time            `json:"updated_at"`
}
