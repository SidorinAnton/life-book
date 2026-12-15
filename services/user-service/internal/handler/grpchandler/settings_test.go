package grpchandler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type mockSettingsService struct {
	getSettingsFn    func(ctx context.Context) (*model.Settings, error)
	updateSettingsFn func(ctx context.Context, params service.UpdateSettingsParams) (*model.Settings, error)
}

func (m *mockSettingsService) GetSettings(ctx context.Context) (*model.Settings, error) {
	return m.getSettingsFn(ctx)
}

func (m *mockSettingsService) UpdateSettings(ctx context.Context, params service.UpdateSettingsParams) (*model.Settings, error) {
	return m.updateSettingsFn(ctx, params)
}

func newTestSettingsServer(svc SettingsService) *SettingsServer {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewSettingsServer(svc, log)
}

func TestSettingsServer_GetSettings_Success(t *testing.T) {
	settingsID := uuid.New()
	userID := uuid.New()
	morning := int16(450)
	weeklyDay := int16(1)
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, time.UTC)

	srv := newTestSettingsServer(&mockSettingsService{
		getSettingsFn: func(ctx context.Context) (*model.Settings, error) {
			return &model.Settings{
				ID:                   settingsID,
				UserID:               userID,
				NotificationsEnabled: true,
				NotificationChannels: model.NotificationChannels{
					Telegram: false,
					Push:     true,
					Email:    false,
				},
				RitualMorningMinutes: &morning,
				RitualWeeklyDay:      &weeklyDay,
				Units:                model.SettingsUnitsMetric,
				Privacy:              model.SettingsPrivacyPrivate,
				CreatedAt:            now,
				UpdatedAt:            now,
			}, nil
		},
	})

	resp, err := srv.GetSettings(context.Background(), &pb.GetSettingsRequest{})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	got := resp.GetSettings()
	if got.GetId() != settingsID.String() || got.GetUserId() != userID.String() {
		t.Errorf("unexpected IDs in response: %+v", got)
	}
	if !got.GetNotificationsEnabled() || !got.GetNotificationChannels().GetPush() {
		t.Errorf("unexpected notifications config: %+v", got)
	}
	if got.GetRitualMorningMinutes() != 450 || got.GetRitualWeeklyDay() != 1 {
		t.Errorf("unexpected ritual fields: %+v", got)
	}
}

func TestSettingsServer_UpdateSettings_SuccessAndClear(t *testing.T) {
	settingsID := uuid.New()
	userID := uuid.New()
	chatID := "555111222"

	srv := newTestSettingsServer(&mockSettingsService{
		updateSettingsFn: func(ctx context.Context, params service.UpdateSettingsParams) (*model.Settings, error) {
			if !params.TelegramChatID.Set || params.TelegramChatID.Value == nil || *params.TelegramChatID.Value != chatID {
				t.Errorf("TelegramChatID: got %+v, want %q", params.TelegramChatID, chatID)
			}
			// Явный сброс ritual_morning_time через clear_ritual_morning_time=true -> Set=true, Value=nil.
			if !params.RitualMorningMinutes.Set || params.RitualMorningMinutes.Value != nil {
				t.Errorf("RitualMorningTime: got %+v, want explicit nil", params.RitualMorningMinutes)
			}
			return &model.Settings{
				ID:             settingsID,
				UserID:         userID,
				TelegramChatID: params.TelegramChatID.Value,
				Units:          model.SettingsUnitsMetric,
				Privacy:        model.SettingsPrivacyPrivate,
			}, nil
		},
	})

	resp, err := srv.UpdateSettings(context.Background(), &pb.UpdateSettingsRequest{
		TelegramChatId:            proto.String(chatID),
		ClearRitualMorningMinutes: proto.Bool(true),
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.GetSettings().GetTelegramChatId() != chatID {
		t.Errorf("TelegramChatId: got %q, want %q", resp.GetSettings().GetTelegramChatId(), chatID)
	}
	if resp.GetSettings().RitualMorningMinutes != nil {
		t.Errorf("RitualMorningTime: got %v, want nil", *resp.GetSettings().RitualMorningMinutes)
	}
}

func TestSettingsServer_UpdateSettings_ConflictSetAndClear(t *testing.T) {
	// В реальности такие взаимоисключающие поля на уровне proto-контракта
	// часто заменяют на oneof или google.protobuf.FieldMask, чтобы само описание схемы
	// не позволяло передать противоречивый запрос.
	srv := newTestSettingsServer(&mockSettingsService{
		updateSettingsFn: func(ctx context.Context, params service.UpdateSettingsParams) (*model.Settings, error) {
			t.Fatal("service UpdateSettings must not be called when both set and clear are provided")
			return nil, nil
		},
	})

	_, err := srv.UpdateSettings(context.Background(), &pb.UpdateSettingsRequest{
		TelegramChatId:      proto.String("12345"),
		ClearTelegramChatId: proto.Bool(true),
	})
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got %T: %v", err, err)
	}
	if st.Code() != codes.InvalidArgument {
		t.Errorf("grpc code: got %v, want %v", st.Code(), codes.InvalidArgument)
	}
}

func TestSettingsServer_ErrorMapping(t *testing.T) {
	const secretDBError = "pq: password authentication failed for user lifebook on host postgres-prod.internal"

	tests := []struct {
		name         string
		svcErr       error
		wantCode     codes.Code
		forbidSubstr string
	}{
		{
			name:     "settings not found -> NotFound",
			svcErr:   service.ErrSettingsNotFound,
			wantCode: codes.NotFound,
		},
		{
			name:     "invalid settings input -> InvalidArgument",
			svcErr:   service.ErrInvalidSettingsInput,
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "empty settings update -> InvalidArgument",
			svcErr:   service.ErrEmptySettingsUpdate,
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "user blocked -> PermissionDenied",
			svcErr:   shaerrors.ErrUserBlocked,
			wantCode: codes.PermissionDenied,
		},
		{
			name:         "unknown error -> Internal without leaking details",
			svcErr:       errors.New(secretDBError),
			wantCode:     codes.Internal,
			forbidSubstr: "postgres-prod.internal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestSettingsServer(&mockSettingsService{
				getSettingsFn: func(ctx context.Context) (*model.Settings, error) {
					return nil, tt.svcErr
				},
			})

			_, err := srv.GetSettings(context.Background(), &pb.GetSettingsRequest{})
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			st, ok := status.FromError(err)
			if !ok {
				t.Fatalf("expected gRPC status error, got %T: %v", err, err)
			}
			if st.Code() != tt.wantCode {
				t.Errorf("grpc code: got %v, want %v (message=%q)", st.Code(), tt.wantCode, st.Message())
			}
			if tt.forbidSubstr != "" && strings.Contains(st.Message(), tt.forbidSubstr) {
				t.Errorf("internal detail leaked in grpc status message: %q", st.Message())
			}
		})
	}
}
