package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/grpcx"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProfileService interface {
	GetProfile(ctx context.Context) (*model.Profile, error)
	UpdateProfile(ctx context.Context, params service.UpdateProfileParams) (*model.Profile, error)
}

type ProfileServer struct {
	pb.UnsafeProfileServiceServer

	profile ProfileService
	log     *slog.Logger
}

func NewProfileServer(profile ProfileService, log *slog.Logger) *ProfileServer {
	return &ProfileServer{profile: profile, log: log}
}

func (s *ProfileServer) GetProfile(ctx context.Context, req *pb.GetProfileRequest) (*pb.ProfileResponse, error) {
	profile, err := s.profile.GetProfile(ctx)
	if err != nil {
		return nil, s.mapError(ctx, err, "get profile")
	}
	return toProfileResponse(profile), nil
}

func (s *ProfileServer) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.ProfileResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	params := service.UpdateProfileParams{
		DisplayName:     db.OptFromPtr(req.DisplayName),
		AvatarURL:       db.OptFromPtr(req.AvatarUrl),
		Sex:             db.OptFromPtrCast[model.ProfileSex](req.Sex),
		HeightCM:        db.OptFromPtr(req.HeightCm),
		Timezone:        db.OptFromPtr(req.Timezone),
		Locale:          db.OptFromPtr(req.Locale),
		DailyKcalTarget: db.OptFromPtr(req.DailyKcalTarget),
		IdealWeightKG:   db.OptFromPtr(req.IdealWeightKg),
		ActivityLevel:   db.OptFromPtrCast[model.ProfileActivityLevel](req.ActivityLevel),
	}

	if req.BirthDate != nil {
		parsed, err := time.Parse(time.DateOnly, *req.BirthDate)
		if err != nil {
			return nil, s.mapError(
				ctx,
				fmt.Errorf("%w: invalid birth_date format, expected YYYY-MM-DD", shaerrors.ErrInvalidInput),
				"update profile",
			)
		}
		params.BirthDate = db.Some(parsed.UTC())
	}

	profile, err := s.profile.UpdateProfile(ctx, params)
	if err != nil {
		return nil, s.mapError(ctx, err, "update profile")
	}
	return toProfileResponse(profile), nil
}

func (s *ProfileServer) mapError(ctx context.Context, err error, op string) error {
	switch {
	case errors.Is(err, service.ErrProfileNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, service.ErrEmptyProfileUpdate):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return grpcx.MapError(err)
	}
}

func toProfileResponse(p *model.Profile) *pb.ProfileResponse {
	if p == nil {
		return nil
	}

	var birthDate *string
	if p.BirthDate != nil {
		formatted := p.BirthDate.UTC().Format(time.DateOnly)
		birthDate = &formatted
	}

	return &pb.ProfileResponse{
		Profile: &pb.Profile{
			Id:              p.ID.String(),
			UserId:          p.UserID.String(),
			DisplayName:     p.DisplayName,
			AvatarUrl:       p.AvatarURL,
			BirthDate:       birthDate,
			Sex:             (*string)(p.Sex),
			HeightCm:        p.HeightCM,
			Timezone:        p.Timezone,
			Locale:          p.Locale,
			DailyKcalTarget: p.DailyKcalTarget,
			IdealWeightKg:   p.IdealWeightKG,
			ActivityLevel:   (*string)(p.ActivityLevel),
		},
	}
}
