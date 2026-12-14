package handler

import (
	"context"
	"log/slog"
	"net/http"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/shared/httpx"
	"google.golang.org/grpc"
)

type ProfileClient interface {
	GetProfile(ctx context.Context, in *pb.GetProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error)
	UpdateProfile(ctx context.Context, in *pb.UpdateProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error)
}

type ProfileHandler struct {
	profile ProfileClient
	log     *slog.Logger
}

func NewProfileHandler(profile ProfileClient, log *slog.Logger) *ProfileHandler {
	return &ProfileHandler{profile: profile, log: log}
}

// ======= HTTP-DTO =======

type updateProfileBody struct {
	DisplayName     *string  `json:"display_name,omitempty"`
	AvatarURL       *string  `json:"avatar_url,omitempty"`
	BirthDate       *string  `json:"birth_date,omitempty"`
	Sex             *string  `json:"sex,omitempty"`
	HeightCM        *float64 `json:"height_cm,omitempty"`
	Timezone        *string  `json:"timezone,omitempty"`
	Locale          *string  `json:"locale,omitempty"`
	DailyKcalTarget *int32   `json:"daily_kcal_target,omitempty"`
	IdealWeightKG   *float64 `json:"ideal_weight_kg,omitempty"`
	ActivityLevel   *string  `json:"activity_level,omitempty"`
}

type profileDTO struct {
	ID              string   `json:"id"`
	UserID          string   `json:"user_id"`
	DisplayName     string   `json:"display_name"`
	AvatarURL       *string  `json:"avatar_url,omitempty"`
	BirthDate       *string  `json:"birth_date,omitempty"`
	Sex             *string  `json:"sex,omitempty"`
	HeightCM        *float64 `json:"height_cm,omitempty"`
	Timezone        string   `json:"timezone"`
	Locale          string   `json:"locale"`
	DailyKcalTarget *int32   `json:"daily_kcal_target,omitempty"`
	IdealWeightKG   *float64 `json:"ideal_weight_kg,omitempty"`
	ActivityLevel   *string  `json:"activity_level,omitempty"`
}

type profileResponse struct {
	Profile *profileDTO `json:"profile"`
}

func toHTTPProfile(p *pb.Profile) *profileDTO {
	if p == nil {
		return nil
	}
	out := &profileDTO{
		ID:          p.GetId(),
		UserID:      p.GetUserId(),
		DisplayName: p.GetDisplayName(),
		Timezone:    p.GetTimezone(),
		Locale:      p.GetLocale(),
	}
	if p.AvatarUrl != nil {
		v := p.GetAvatarUrl()
		out.AvatarURL = &v
	}
	if p.BirthDate != nil {
		v := p.GetBirthDate()
		out.BirthDate = &v
	}
	if p.Sex != nil {
		v := p.GetSex()
		out.Sex = &v
	}
	if p.HeightCm != nil {
		v := p.GetHeightCm()
		out.HeightCM = &v
	}
	if p.DailyKcalTarget != nil {
		v := p.GetDailyKcalTarget()
		out.DailyKcalTarget = &v
	}
	if p.IdealWeightKg != nil {
		v := p.GetIdealWeightKg()
		out.IdealWeightKG = &v
	}
	if p.ActivityLevel != nil {
		v := p.GetActivityLevel()
		out.ActivityLevel = &v
	}
	return out
}

// ======= Хендлеры =======

// Get godoc
// @Summary      Профиль пользователя
// @Description  Возвращает профиль текущего аутентифицированного пользователя.
// @Tags         profile
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200      {object}  profileResponse
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      404      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /users/me [get]
func (h *ProfileHandler) Get(w http.ResponseWriter, r *http.Request) {
	resp, err := h.profile.GetProfile(r.Context(), &pb.GetProfileRequest{})
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, profileResponse{
		Profile: toHTTPProfile(resp.GetProfile()),
	})
}

// PatchUpdate godoc
// @Summary      Обновление профиля пользователя
// @Description  Частично обновляет профиль текущего пользователя и возвращает актуальные данные.
// @Tags         profile
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      updateProfileBody  true  "Поля для частичного обновления профиля"
// @Success      200      {object}  profileResponse
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /users/me [patch]
func (h *ProfileHandler) PatchUpdate(w http.ResponseWriter, r *http.Request) {
	var body updateProfileBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	resp, err := h.profile.UpdateProfile(r.Context(), &pb.UpdateProfileRequest{
		DisplayName:     body.DisplayName,
		AvatarUrl:       body.AvatarURL,
		BirthDate:       body.BirthDate,
		Sex:             body.Sex,
		HeightCm:        body.HeightCM,
		Timezone:        body.Timezone,
		Locale:          body.Locale,
		DailyKcalTarget: body.DailyKcalTarget,
		IdealWeightKg:   body.IdealWeightKG,
		ActivityLevel:   body.ActivityLevel,
	})
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, profileResponse{
		Profile: toHTTPProfile(resp.GetProfile()),
	})
}
