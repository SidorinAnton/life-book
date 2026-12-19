package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/google/uuid"
)

func insertTestSettingsRow(t *testing.T, ctx context.Context, userID uuid.UUID) {
	t.Helper()
	const q = `
		INSERT INTO settings (user_id)
		VALUES ($1)
	`
	if _, err := testPool.Exec(ctx, q, userID); err != nil {
		t.Fatalf("insert test settings: %v", err)
	}
}

func TestSettingsRepository_GetAndUpdateByUserID(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	userID := createTestUser(t, ctx, "settings-owner@example.com")
	insertTestSettingsRow(t, ctx, userID)

	repo := NewSettingsRepository(testPool)

	// 1. Проверяем стартовые значения по умолчанию после вставки строки.
	got, err := repo.GetByUserID(ctx, userID)
	if err != nil {
		t.Fatalf("GetByUserID failed: %v", err)
	}
	if got.UserID != userID || got.Units != model.SettingsUnitsMetric || got.Privacy != model.SettingsPrivacyPrivate {
		t.Fatalf("unexpected initial settings: %+v", got)
	}
	if got.NotificationsEnabled {
		t.Fatalf("NotificationsEnabled: got true, want false")
	}
	if got.NotificationChannels.Telegram || got.NotificationChannels.Push || got.NotificationChannels.Email {
		t.Fatalf("unexpected initial notification channels: %+v", got.NotificationChannels)
	}

	// 2. Обновляем часть полей, включая каналы, время/день ритуала и chat_id.
	chatID := "987654321"
	morning := int16(450)
	weeklyDay := int16(7)
	units := model.SettingsUnitsImperial
	channels := model.NotificationChannels{
		Telegram: true,
		Push:     false,
		Email:    true,
	}

	updated, err := repo.UpdateByUserID(ctx, userID, UpdateSettingsParams{
		NotificationsEnabled: db.Optional[bool]{Set: true, Value: boolPtr(true)},
		NotificationChannels: db.Optional[model.NotificationChannels]{Set: true, Value: &channels},
		TelegramChatID:       db.Optional[string]{Set: true, Value: &chatID},
		RitualMorningMinutes: db.Optional[int16]{Set: true, Value: &morning},
		RitualWeeklyDay:      db.Optional[int16]{Set: true, Value: &weeklyDay},
		Units:                db.Optional[model.SettingsUnits]{Set: true, Value: &units},
	})
	if err != nil {
		t.Fatalf("UpdateByUserID failed: %v", err)
	}
	if !updated.NotificationsEnabled {
		t.Fatalf("NotificationsEnabled: got false, want true")
	}
	if !updated.NotificationChannels.Telegram || !updated.NotificationChannels.Email || updated.NotificationChannels.Push {
		t.Fatalf("unexpected updated channels: %+v", updated.NotificationChannels)
	}
	if updated.TelegramChatID == nil || *updated.TelegramChatID != "987654321" {
		t.Fatalf("TelegramChatID: got %+v, want 987654321", updated.TelegramChatID)
	}
	if updated.RitualMorningMinutes == nil || *updated.RitualMorningMinutes != 450 {
		var gotVal any
		if updated.RitualMorningMinutes != nil {
			gotVal = *updated.RitualMorningMinutes
		}
		t.Fatalf("RitualMorningTime: got %v, want 07:30:00", gotVal)
	}
	if updated.RitualWeeklyDay == nil || *updated.RitualWeeklyDay != 7 {
		t.Fatalf("RitualWeeklyDay: got %+v, want 7", updated.RitualWeeklyDay)
	}
	if updated.Units != model.SettingsUnitsImperial {
		t.Fatalf("Units: got %v, want %v", updated.Units, model.SettingsUnitsImperial)
	}

	// 3. Проверяем честный PATCH: явный сброс полей в NULL (Set=true, Value=nil),
	// а другие поля (например, Units) при Set=false остаются нетронутыми.
	// В реальности для интеграционных тестов репозитория удобно проверять и повторный SELECT из БД,
	// чтобы убедиться, что состояние действительно закоммитилось и перечиталось.
	cleared, err := repo.UpdateByUserID(ctx, userID, UpdateSettingsParams{
		TelegramChatID:       db.Optional[string]{Set: true, Value: nil},
		RitualMorningMinutes: db.Optional[int16]{Set: true, Value: nil},
		RitualWeeklyDay:      db.Optional[int16]{Set: true, Value: nil},
	})
	if err != nil {
		t.Fatalf("UpdateByUserID clear fields failed: %v", err)
	}
	if cleared.TelegramChatID != nil {
		t.Fatalf("TelegramChatID: got %v, want nil after clear", *cleared.TelegramChatID)
	}
	if cleared.RitualMorningMinutes != nil {
		t.Fatalf("RitualMorningTime: got %v, want nil after clear", *cleared.RitualMorningMinutes)
	}
	if cleared.RitualWeeklyDay != nil {
		t.Fatalf("RitualWeeklyDay: got %v, want nil after clear", *cleared.RitualWeeklyDay)
	}
	if cleared.Units != model.SettingsUnitsImperial {
		t.Fatalf("Units: got %v, want preserved %v", cleared.Units, model.SettingsUnitsImperial)
	}
}

func TestSettingsRepository_GetByUserID_NotFound(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	repo := NewSettingsRepository(testPool)
	_, err := repo.GetByUserID(ctx, uuid.New())
	if !errors.Is(err, ErrSettingsNotFound) {
		t.Fatalf("got err %v, want %v", err, ErrSettingsNotFound)
	}
}

func TestSettingsRepository_UpdateByUserID_EmptyParams(t *testing.T) {
	ctx := context.Background()
	resetDB(t, ctx)

	userID := createTestUser(t, ctx, "settings-empty@example.com")
	insertTestSettingsRow(t, ctx, userID)

	repo := NewSettingsRepository(testPool)
	_, err := repo.UpdateByUserID(ctx, userID, UpdateSettingsParams{})
	if !errors.Is(err, ErrNoSettingsFields) {
		t.Fatalf("got err %v, want %v", err, ErrNoSettingsFields)
	}
}

func boolPtr(v bool) *bool {
	return &v
}
