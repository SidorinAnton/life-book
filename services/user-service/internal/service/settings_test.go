package service

import (
	"context"
	"errors"
	"testing"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
)

type mockSettingsStore struct {
	getByUserIDFn    func(ctx context.Context, userID uuid.UUID) (*model.Settings, error)
	updateByUserIDFn func(ctx context.Context, userID uuid.UUID, params repository.UpdateSettingsParams) (*model.Settings, error)
}

func (m *mockSettingsStore) GetByUserID(ctx context.Context, userID uuid.UUID) (*model.Settings, error) {
	if m.getByUserIDFn == nil {
		return nil, repository.ErrSettingsNotFound
	}
	return m.getByUserIDFn(ctx, userID)
}

func (m *mockSettingsStore) UpdateByUserID(ctx context.Context, userID uuid.UUID, params repository.UpdateSettingsParams) (*model.Settings, error) {
	if m.updateByUserIDFn == nil {
		return nil, repository.ErrSettingsNotFound
	}
	return m.updateByUserIDFn(ctx, userID, params)
}

func TestSettingsService_GetSettings_Success(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	}
	store := &mockSettingsStore{
		getByUserIDFn: func(ctx context.Context, uid uuid.UUID) (*model.Settings, error) {
			if uid != userID {
				t.Fatalf("userID: got %v, want %v", uid, userID)
			}
			return &model.Settings{
				ID:                   uuid.New(),
				UserID:               uid,
				NotificationsEnabled: true,
				Units:                model.SettingsUnitsMetric,
				Privacy:              model.SettingsPrivacyPrivate,
			}, nil
		},
	}

	svc := NewSettingsService(store, users)
	got, err := svc.GetSettings(ctx)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got.UserID != userID || got.Units != model.SettingsUnitsMetric {
		t.Errorf("unexpected settings: %+v", got)
	}
}

func TestSettingsService_GetSettings_BlockedUser(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	storeCalled := false
	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusBlocked, Role: model.RoleUser}, nil
		},
	}
	store := &mockSettingsStore{
		getByUserIDFn: func(ctx context.Context, uid uuid.UUID) (*model.Settings, error) {
			storeCalled = true
			return nil, nil
		},
	}

	svc := NewSettingsService(store, users)
	_, err := svc.GetSettings(ctx)
	if !errors.Is(err, shaerrors.ErrUserBlocked) {
		t.Fatalf("got err %v, want %v", err, shaerrors.ErrUserBlocked)
	}
	if storeCalled {
		t.Fatal("settings store must not be called for blocked user")
	}
}

func TestSettingsService_GetSettings_NotFound(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	}
	store := &mockSettingsStore{
		getByUserIDFn: func(ctx context.Context, uid uuid.UUID) (*model.Settings, error) {
			return nil, repository.ErrSettingsNotFound
		},
	}

	svc := NewSettingsService(store, users)
	_, err := svc.GetSettings(ctx)
	if !errors.Is(err, ErrSettingsNotFound) {
		t.Fatalf("got err %v, want %v", err, ErrSettingsNotFound)
	}
}

func TestSettingsService_UpdateSettings_NormalizesAndClearsFields(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	rawChatID := "  123456789  "
	morning := int16(450)
	weeklyDay := int16(1)
	units := model.SettingsUnitsImperial

	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	}

	// В реальности при проверке сложной структуры входных параметров репозитория
	// удобно использовать testify/assert или deep.Equal, чтобы не писать десятки ручных проверок.
	store := &mockSettingsStore{
		updateByUserIDFn: func(ctx context.Context, uid uuid.UUID, params repository.UpdateSettingsParams) (*model.Settings, error) {
			if uid != userID {
				t.Fatalf("userID: got %v, want %v", uid, userID)
			}
			if !params.TelegramChatID.Set || params.TelegramChatID.Value == nil || *params.TelegramChatID.Value != "123456789" {
				t.Fatalf("TelegramChatID: got %+v, want trimmed 123456789", params.TelegramChatID)
			}
			if !params.RitualMorningMinutes.Set || params.RitualMorningMinutes.Value == nil || *params.RitualMorningMinutes.Value != 450 {
				t.Fatalf("RitualMorningMinutes: got %+v, want 07:30:00", params.RitualMorningMinutes)
			}
			if !params.RitualEveningMinutes.Set || params.RitualEveningMinutes.Value != nil {
				t.Fatalf("RitualEveningMinutes: got %+v, want explicit nil (Set=true, Value=nil)", params.RitualEveningMinutes)
			}
			if !params.RitualWeeklyDay.Set || params.RitualWeeklyDay.Value == nil || *params.RitualWeeklyDay.Value != 1 {
				t.Fatalf("RitualWeeklyDay: got %+v, want 1", params.RitualWeeklyDay)
			}
			if !params.Units.Set || params.Units.Value == nil || *params.Units.Value != model.SettingsUnitsImperial {
				t.Fatalf("Units: got %+v, want imperial", params.Units)
			}
			return &model.Settings{
				ID:                   uuid.New(),
				UserID:               uid,
				TelegramChatID:       params.TelegramChatID.Value,
				RitualMorningMinutes: params.RitualMorningMinutes.Value,
				RitualWeeklyDay:      params.RitualWeeklyDay.Value,
				Units:                *params.Units.Value,
				Privacy:              model.SettingsPrivacyPrivate,
			}, nil
		},
	}

	svc := NewSettingsService(store, users)
	updated, err := svc.UpdateSettings(ctx, UpdateSettingsParams{
		TelegramChatID:       repository.Optional[string]{Set: true, Value: &rawChatID},
		RitualMorningMinutes: repository.Optional[int16]{Set: true, Value: &morning},
		RitualEveningMinutes: repository.Optional[int16]{Set: true, Value: nil}, // явный сброс в NULL
		RitualWeeklyDay:      repository.Optional[int16]{Set: true, Value: &weeklyDay},
		Units:                repository.Optional[model.SettingsUnits]{Set: true, Value: &units},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if updated.Units != model.SettingsUnitsImperial {
		t.Errorf("Units: got %v, want %v", updated.Units, model.SettingsUnitsImperial)
	}
}

func TestSettingsService_UpdateSettings_ValidationErrors(t *testing.T) {
	userID := uuid.New()
	ctx := ctxWithUserID(userID)

	badTime := int16(1500)
	badDay := int16(8)
	blankChatID := "   "

	tests := []struct {
		name   string
		params UpdateSettingsParams
	}{
		{
			name:   "empty update",
			params: UpdateSettingsParams{},
		},
		{
			name: "invalid time of day",
			params: UpdateSettingsParams{
				RitualMorningMinutes: repository.Optional[int16]{Set: true, Value: &badTime},
			},
		},
		{
			name: "invalid weekly day",
			params: UpdateSettingsParams{
				RitualWeeklyDay: repository.Optional[int16]{Set: true, Value: &badDay},
			},
		},
		{
			name: "blank telegram chat id",
			params: UpdateSettingsParams{
				TelegramChatID: repository.Optional[string]{Set: true, Value: &blankChatID},
			},
		},
	}

	users := &mockUserStore{
		getByIDFn: func(ctx context.Context, id uuid.UUID) (*model.User, error) {
			return &model.User{ID: id, Status: model.StatusActive, Role: model.RoleUser}, nil
		},
	}
	svc := NewSettingsService(&mockSettingsStore{}, users)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.UpdateSettings(ctx, tt.params)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !errors.Is(err, ErrInvalidSettingsInput) && !errors.Is(err, ErrEmptySettingsUpdate) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
