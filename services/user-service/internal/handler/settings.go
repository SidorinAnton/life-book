package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/grpcx"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SettingsService interface {
	GetSettings(ctx context.Context) (*model.Settings, error)
	UpdateSettings(ctx context.Context, params service.UpdateSettingsParams) (*model.Settings, error)
}

type SettingsServer struct {
	pb.UnsafeSettingsServiceServer

	settings SettingsService
	log      *slog.Logger
}

func NewSettingsServer(settings SettingsService, log *slog.Logger) *SettingsServer {
	return &SettingsServer{settings: settings, log: log}
}

func (s *SettingsServer) GetSettings(ctx context.Context, _ *pb.GetSettingsRequest) (*pb.SettingsResponse, error) {
	settings, err := s.settings.GetSettings(ctx)
	if err != nil {
		return nil, s.mapError(ctx, err, "get settings")
	}
	return toSettingsResponse(settings), nil
}

func (s *SettingsServer) UpdateSettings(ctx context.Context, req *pb.UpdateSettingsRequest) (*pb.SettingsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	params, err := toUpdateSettingsParams(req)
	if err != nil {
		return nil, s.mapError(ctx, err, "update settings")
	}
	settings, err := s.settings.UpdateSettings(ctx, params)
	if err != nil {
		return nil, s.mapError(ctx, err, "update settings")
	}
	return toSettingsResponse(settings), nil
}

func (s *SettingsServer) mapError(ctx context.Context, err error, op string) error {
	switch {
	case errors.Is(err, service.ErrSettingsNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, service.ErrInvalidSettingsInput),
		errors.Is(err, service.ErrEmptySettingsUpdate):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return grpcx.MapError(err)
	}
}

func toUpdateSettingsParams(req *pb.UpdateSettingsRequest) (service.UpdateSettingsParams, error) {
	var params service.UpdateSettingsParams

	params.NotificationsEnabled = db.OptFromPtr(req.NotificationsEnabled)

	if req.NotificationChannels != nil {
		params.NotificationChannels = db.Some(model.NotificationChannels{
			Telegram: req.GetNotificationChannels().GetTelegram(),
			Push:     req.GetNotificationChannels().GetPush(),
			Email:    req.GetNotificationChannels().GetEmail(),
		})
	}

	telegramChatID, err := buildStringOptional(req.TelegramChatId, req.GetClearTelegramChatId(), "telegram_chat_id")
	if err != nil {
		return params, err
	}
	params.TelegramChatID = telegramChatID

	params.DNDEnabled = db.OptFromPtr(req.DndEnabled)

	dndStart, err := buildInt16Optional(req.DndStartMinutes, req.GetClearDndStartMinutes(), "dnd_start_time")
	if err != nil {
		return params, err
	}
	params.DNDStartMinutes = dndStart

	dndEnd, err := buildInt16Optional(req.DndEndMinutes, req.GetClearDndEndMinutes(), "dnd_end_time")
	if err != nil {
		return params, err
	}
	params.DNDEndMinutes = dndEnd

	ritualMorning, err := buildInt16Optional(req.RitualMorningMinutes, req.GetClearRitualMorningMinutes(), "ritual_morning_time")
	if err != nil {
		return params, err
	}
	params.RitualMorningMinutes = ritualMorning

	ritualEvening, err := buildInt16Optional(req.RitualEveningMinutes, req.GetClearRitualEveningMinutes(), "ritual_evening_time")
	if err != nil {
		return params, err
	}
	params.RitualEveningMinutes = ritualEvening

	weeklyDay, err := buildWeeklyDayOptional(req.RitualWeeklyDay, req.GetClearRitualWeeklyDay())
	if err != nil {
		return params, err
	}
	params.RitualWeeklyDay = weeklyDay

	if req.Units != nil {
		params.Units = db.Some(model.SettingsUnits(req.GetUnits()))
	}
	if req.Privacy != nil {
		params.Privacy = db.Some(model.SettingsPrivacy(req.GetPrivacy()))
	}

	return params, nil
}

func buildStringOptional(val *string, clear bool, field string) (db.Optional[string], error) {
	if clear && val != nil {
		return db.None[string](), fmt.Errorf("%w: cannot set and clear %s simultaneously", shaerrors.ErrInvalidInput, field)
	}
	if clear {
		return db.Null[string](), nil
	}
	if val != nil {
		return db.Some(*val), nil
	}
	return db.None[string](), nil
}

func buildInt16Optional(val *int32, clear bool, field string) (db.Optional[int16], error) {
	if clear && val != nil {
		return db.None[int16](), fmt.Errorf("%w: cannot set and clear %s simultaneously", shaerrors.ErrInvalidInput, field)
	}
	if clear {
		return db.Null[int16](), nil
	}
	if val != nil {
		raw := *val
		if raw < math.MinInt16 || raw > math.MaxInt16 {
			return db.None[int16](), fmt.Errorf("%w: %s out of int16 range", shaerrors.ErrInvalidInput, field)
		}
		return db.Some(int16(raw)), nil
	}
	return db.None[int16](), nil
}

func buildWeeklyDayOptional(val *int32, clear bool) (db.Optional[int16], error) {
	if clear && val != nil {
		return db.None[int16](), fmt.Errorf("%w: cannot set and clear ritual_weekly_day simultaneously", shaerrors.ErrInvalidInput)
	}
	if clear {
		return db.Null[int16](), nil
	}
	if val != nil {
		raw := *val
		if raw < math.MinInt16 || raw > math.MaxInt16 {
			return db.None[int16](), fmt.Errorf("%w: ritual_weekly_day out of int16 range", shaerrors.ErrInvalidInput)
		}
		return db.Some(int16(raw)), nil
	}
	return db.None[int16](), nil
}

func toSettingsResponse(s *model.Settings) *pb.SettingsResponse {
	if s == nil {
		return nil
	}

	var telegramChatID *string
	if s.TelegramChatID != nil {
		telegramChatID = proto.String(*s.TelegramChatID)
	}

	toInt32 := func(p *int16) *int32 {
		if p == nil {
			return nil
		}
		return proto.Int32(int32(*p))
	}

	return &pb.SettingsResponse{
		Settings: &pb.Settings{
			Id:                   s.ID.String(),
			UserId:               s.UserID.String(),
			NotificationsEnabled: s.NotificationsEnabled,
			NotificationChannels: &pb.NotificationChannels{
				Telegram: s.NotificationChannels.Telegram,
				Push:     s.NotificationChannels.Push,
				Email:    s.NotificationChannels.Email,
			},
			TelegramChatId:       telegramChatID,
			DndEnabled:           s.DNDEnabled,
			DndStartMinutes:      toInt32(s.DNDStartMinutes),
			DndEndMinutes:        toInt32(s.DNDEndMinutes),
			RitualMorningMinutes: toInt32(s.RitualMorningMinutes),
			RitualEveningMinutes: toInt32(s.RitualEveningMinutes),
			RitualWeeklyDay:      toInt32(s.RitualWeeklyDay),
			Units:                string(s.Units),
			Privacy:              string(s.Privacy),
			CreatedAt:            timestamppb.New(s.CreatedAt),
			UpdatedAt:            timestamppb.New(s.UpdatedAt),
		},
	}
}
