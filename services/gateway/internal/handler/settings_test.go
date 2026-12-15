package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type mockSettingsClient struct {
	getSettingsFn    func(ctx context.Context, in *pb.GetSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error)
	updateSettingsFn func(ctx context.Context, in *pb.UpdateSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error)
}

func (m *mockSettingsClient) GetSettings(ctx context.Context, in *pb.GetSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error) {
	return m.getSettingsFn(ctx, in, opts...)
}

func (m *mockSettingsClient) UpdateSettings(ctx context.Context, in *pb.UpdateSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error) {
	return m.updateSettingsFn(ctx, in, opts...)
}

func newTestSettingsHandler(client SettingsClient) *SettingsHandler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewSettingsHandler(client, log)
}

func TestSettingsHandler_Get_Success(t *testing.T) {
	chatID := "987654321"
	morningMin := int32(450)
	weeklyDay := int32(1)

	client := &mockSettingsClient{
		getSettingsFn: func(ctx context.Context, in *pb.GetSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error) {
			if in == nil {
				t.Fatal("expected non-nil GetSettingsRequest")
			}
			return &pb.SettingsResponse{
				Settings: &pb.Settings{
					Id:                   "22222222-2222-2222-2222-222222222222",
					UserId:               "11111111-1111-1111-1111-111111111111",
					NotificationsEnabled: true,
					NotificationChannels: &pb.NotificationChannels{
						Telegram: true,
						Push:     false,
						Email:    false,
					},
					TelegramChatId:       &chatID,
					DndEnabled:           false,
					RitualMorningMinutes: &morningMin,
					RitualWeeklyDay:      &weeklyDay,
					Units:                "metric",
					Privacy:              "private",
				},
			}, nil
		},
	}

	h := newTestSettingsHandler(client)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me/settings", nil)
	rec := httptest.NewRecorder()

	h.Get(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var got SettingsResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Settings == nil {
		t.Fatal("expected non-nil settings in response")
	}
	if got.Settings.ID != "22222222-2222-2222-2222-222222222222" || got.Settings.UserID != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("unexpected ids in response: %+v", got.Settings)
	}
	if got.Settings.TelegramChatID == nil || *got.Settings.TelegramChatID != chatID {
		t.Errorf("unexpected telegram_chat_id: %+v", got.Settings.TelegramChatID)
	}
	if got.Settings.RitualMorningMinutes == nil || *got.Settings.RitualMorningMinutes != morningMin {
		t.Errorf("unexpected ritual_morning_minutes: %+v", got.Settings.RitualMorningMinutes)
	}
	if got.Settings.Units != "metric" || got.Settings.Privacy != "private" {
		t.Errorf("unexpected units/privacy: %+v", got.Settings)
	}
}

func TestSettingsHandler_PatchUpdate_UpdateAndClearNull(t *testing.T) {
	// В реальности для PATCH-эндпоинтов с поддержкой явного null полезно тестировать
	// три кейса отдельно: поле не передано (не трогаем), поле передано как null (clear_*=true),
	// и поле передано со значением (устанавливаем новое значение).
	payload := `{
		"notifications_enabled": true,
		"telegram_chat_id": null,
		"ritual_morning_minutes": 480,
		"units": "imperial"
	}`

	client := &mockSettingsClient{
		updateSettingsFn: func(ctx context.Context, in *pb.UpdateSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error) {
			if in == nil {
				t.Fatal("expected non-nil UpdateSettingsRequest")
			}
			if in.GetClearTelegramChatId() != true {
				t.Errorf("expected ClearTelegramChatId=true when telegram_chat_id is null, got %v", in.GetClearTelegramChatId())
			}
			if in.TelegramChatId != nil {
				t.Errorf("expected TelegramChatId=nil when clearing, got %q", in.GetTelegramChatId())
			}
			if in.GetRitualMorningMinutes() != 480 {
				t.Errorf("RitualMorningMinutes: got %d, want 480", in.GetRitualMorningMinutes())
			}
			if in.GetUnits() != "imperial" {
				t.Errorf("Units: got %q, want imperial", in.GetUnits())
			}
			return &pb.SettingsResponse{
				Settings: &pb.Settings{
					Id:                   "22222222-2222-2222-2222-222222222222",
					UserId:               "11111111-1111-1111-1111-111111111111",
					NotificationsEnabled: true,
					NotificationChannels: &pb.NotificationChannels{},
					TelegramChatId:       nil,
					RitualMorningMinutes: proto.Int32(480),
					Units:                "imperial",
					Privacy:              "private",
				},
			}, nil
		},
	}

	h := newTestSettingsHandler(client)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me/settings", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.PatchUpdate(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var got SettingsResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Settings == nil || got.Settings.TelegramChatID != nil {
		t.Fatalf("expected cleared telegram_chat_id in response, got %+v", got.Settings)
	}
	if got.Settings.RitualMorningMinutes == nil || *got.Settings.RitualMorningMinutes != 480 {
		t.Fatalf("expected ritual_morning_minutes=480 in response, got %+v", got.Settings)
	}
}

func TestSettingsHandler_PatchUpdate_InvalidJSON(t *testing.T) {
	client := &mockSettingsClient{
		updateSettingsFn: func(ctx context.Context, in *pb.UpdateSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error) {
			t.Fatal("gRPC UpdateSettings must not be called on invalid JSON")
			return nil, nil
		},
	}

	h := newTestSettingsHandler(client)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me/settings", bytes.NewBufferString(`{"units":`))
	rec := httptest.NewRecorder()

	h.PatchUpdate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestSettingsHandler_Get_NotFoundMapsTo404(t *testing.T) {
	client := &mockSettingsClient{
		getSettingsFn: func(ctx context.Context, in *pb.GetSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error) {
			return nil, status.Error(codes.NotFound, "settings not found")
		},
	}

	h := newTestSettingsHandler(client)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me/settings", nil)
	rec := httptest.NewRecorder()

	h.Get(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}
