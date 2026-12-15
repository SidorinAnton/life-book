package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/shared/httpx"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

type SettingsClient interface {
	GetSettings(ctx context.Context, in *pb.GetSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error)
	UpdateSettings(ctx context.Context, in *pb.UpdateSettingsRequest, opts ...grpc.CallOption) (*pb.SettingsResponse, error)
}

type SettingsHandler struct {
	Settings SettingsClient
	log      *slog.Logger
}

func NewSettingsHandler(settings SettingsClient, log *slog.Logger) *SettingsHandler {
	return &SettingsHandler{Settings: settings, log: log}
}

// ======= HTTP-DTO =======

type optionalJSON[T any] struct {
	Set   bool
	Value *T
}

func (o *optionalJSON[T]) UnmarshalJSON(data []byte) error {
	o.Set = true

	// В encoding/json кастомный UnmarshalJSON вызывается только если ключ реально присутствовал в объекте.
	trimmed := string(data)
	if trimmed == "null" {
		o.Value = nil
		return nil
	}

	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("unmarshal optional value: %w", err)
	}
	o.Value = &v
	return nil
}

type notificationChannelsDTO struct {
	Telegram bool `json:"telegram"`
	Push     bool `json:"push"`
	Email    bool `json:"email"`
}

type updateSettingsBody struct {
	NotificationsEnabled *bool                    `json:"notifications_enabled,omitempty"`
	NotificationChannels *notificationChannelsDTO `json:"notification_channels,omitempty"`
	TelegramChatID       optionalJSON[string]     `json:"telegram_chat_id"`
	DNDEnabled           *bool                    `json:"dnd_enabled,omitempty"`
	DNDStartMinutes      optionalJSON[int32]      `json:"dnd_start_minutes"`
	DNDEndMinutes        optionalJSON[int32]      `json:"dnd_end_minutes"`
	RitualMorningMinutes optionalJSON[int32]      `json:"ritual_morning_minutes"`
	RitualEveningMinutes optionalJSON[int32]      `json:"ritual_evening_minutes"`
	RitualWeeklyDay      optionalJSON[int32]      `json:"ritual_weekly_day"`
	Units                *string                  `json:"units,omitempty"`
	Privacy              *string                  `json:"privacy,omitempty"`
}

type SettingsDTO struct {
	ID                   string                  `json:"id"`
	UserID               string                  `json:"user_id"`
	NotificationsEnabled bool                    `json:"notifications_enabled"`
	NotificationChannels notificationChannelsDTO `json:"notification_channels"`
	TelegramChatID       *string                 `json:"telegram_chat_id,omitempty"`
	DNDEnabled           bool                    `json:"dnd_enabled"`
	DNDStartMinutes      *int32                  `json:"dnd_start_minutes,omitempty"`
	DNDEndMinutes        *int32                  `json:"dnd_end_minutes,omitempty"`
	RitualMorningMinutes *int32                  `json:"ritual_morning_minutes,omitempty"`
	RitualEveningMinutes *int32                  `json:"ritual_evening_minutes,omitempty"`
	RitualWeeklyDay      *int32                  `json:"ritual_weekly_day,omitempty"`
	Units                string                  `json:"units"`
	Privacy              string                  `json:"privacy"`
}

type SettingsResponse struct {
	Settings *SettingsDTO `json:"settings"`
}

func toHTTPSettings(s *pb.Settings) *SettingsDTO {
	if s == nil {
		return nil
	}

	var ch notificationChannelsDTO
	if s.GetNotificationChannels() != nil {
		ch = notificationChannelsDTO{
			Telegram: s.GetNotificationChannels().GetTelegram(),
			Push:     s.GetNotificationChannels().GetPush(),
			Email:    s.GetNotificationChannels().GetEmail(),
		}
	}

	out := &SettingsDTO{
		ID:                   s.GetId(),
		UserID:               s.GetUserId(),
		NotificationsEnabled: s.GetNotificationsEnabled(),
		NotificationChannels: ch,
		DNDEnabled:           s.GetDndEnabled(),
		Units:                s.GetUnits(),
		Privacy:              s.GetPrivacy(),
	}

	if s.TelegramChatId != nil {
		out.TelegramChatID = proto.String(s.GetTelegramChatId())
	}
	if s.DndStartMinutes != nil {
		out.DNDStartMinutes = proto.Int32(s.GetDndStartMinutes())
	}
	if s.DndEndMinutes != nil {
		out.DNDEndMinutes = proto.Int32(s.GetDndEndMinutes())
	}
	if s.RitualMorningMinutes != nil {
		out.RitualMorningMinutes = proto.Int32(s.GetRitualMorningMinutes())
	}
	if s.RitualEveningMinutes != nil {
		out.RitualEveningMinutes = proto.Int32(s.GetRitualEveningMinutes())
	}
	if s.RitualWeeklyDay != nil {
		out.RitualWeeklyDay = proto.Int32(s.GetRitualWeeklyDay())
	}

	return out
}

func toGRPCUpdateSettingsRequest(body updateSettingsBody) *pb.UpdateSettingsRequest {
	req := &pb.UpdateSettingsRequest{
		NotificationsEnabled: body.NotificationsEnabled,
		Units:                body.Units,
		Privacy:              body.Privacy,
		DndEnabled:           body.DNDEnabled,
	}
	if body.NotificationChannels != nil {
		req.NotificationChannels = &pb.NotificationChannels{
			Telegram: body.NotificationChannels.Telegram,
			Push:     body.NotificationChannels.Push,
			Email:    body.NotificationChannels.Email,
		}
	}
	if body.TelegramChatID.Set {
		if body.TelegramChatID.Value == nil {
			req.ClearTelegramChatId = proto.Bool(true)
		} else {
			req.TelegramChatId = proto.String(*body.TelegramChatID.Value)
		}
	}
	if body.DNDStartMinutes.Set {
		if body.DNDStartMinutes.Value == nil {
			req.ClearDndStartMinutes = proto.Bool(true)
		} else {
			req.DndStartMinutes = proto.Int32(*body.DNDStartMinutes.Value)
		}
	}
	if body.DNDEndMinutes.Set {
		if body.DNDEndMinutes.Value == nil {
			req.ClearDndEndMinutes = proto.Bool(true)
		} else {
			req.DndEndMinutes = proto.Int32(*body.DNDEndMinutes.Value)
		}
	}
	if body.RitualMorningMinutes.Set {
		if body.RitualMorningMinutes.Value == nil {
			req.ClearRitualMorningMinutes = proto.Bool(true)
		} else {
			req.RitualMorningMinutes = proto.Int32(*body.RitualMorningMinutes.Value)
		}
	}
	if body.RitualEveningMinutes.Set {
		if body.RitualEveningMinutes.Value == nil {
			req.ClearRitualEveningMinutes = proto.Bool(true)
		} else {
			req.RitualEveningMinutes = proto.Int32(*body.RitualEveningMinutes.Value)
		}
	}
	if body.RitualWeeklyDay.Set {
		if body.RitualWeeklyDay.Value == nil {
			req.ClearRitualWeeklyDay = proto.Bool(true)
		} else {
			req.RitualWeeklyDay = proto.Int32(*body.RitualWeeklyDay.Value)
		}
	}

	return req
}

// ======= Хендлеры =======

// Get godoc
// @Summary      Настройки пользователя
// @Description  Возвращает настройки текущего аутентифицированного пользователя.
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200      {object}  SettingsResponse
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      404      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /users/me/settings [get]
func (h *SettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	resp, err := h.Settings.GetSettings(r.Context(), &pb.GetSettingsRequest{})
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, SettingsResponse{
		Settings: toHTTPSettings(resp.GetSettings()),
	})
}

// PatchUpdate godoc
// @Summary      Обновление настроек пользователя
// @Description  Частично обновляет настройки текущего пользователя и возвращает актуальные данные.
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      updateSettingsBody  true  "Поля для частичного обновления настроек"
// @Success      200      {object}  SettingsResponse
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /users/me/settings [patch]
func (h *SettingsHandler) PatchUpdate(w http.ResponseWriter, r *http.Request) {
	var body updateSettingsBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	resp, err := h.Settings.UpdateSettings(r.Context(), toGRPCUpdateSettingsRequest(body))
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, SettingsResponse{
		Settings: toHTTPSettings(resp.GetSettings()),
	})
}
