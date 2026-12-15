package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"

	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
)

var (
	ErrProfileNotFound = errors.New("profile not found")
)

type ProfileStore interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*model.Profile, error)
	UpdateByUserID(ctx context.Context, userID uuid.UUID, params repository.UpdateProfileParams) (*model.Profile, error)
}

type ProfileUserReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type UpdateProfileParams struct {
	DisplayName     *string
	AvatarURL       *string
	BirthDate       *time.Time
	Sex             *model.ProfileSex
	HeightCM        *float64
	Timezone        *string
	Locale          *string
	DailyKcalTarget *int32
	IdealWeightKG   *float64
	ActivityLevel   *model.ProfileActivityLevel
}

type ProfileService struct {
	profile ProfileStore
	users   ProfileUserReader
}

func NewProfileService(profile ProfileStore, users ProfileUserReader) *ProfileService {
	return &ProfileService{
		profile: profile,
		users:   users,
	}
}

func (s *ProfileService) GetProfile(ctx context.Context) (*model.Profile, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if s.users != nil {
		user, err := s.users.GetByID(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("get user for profile: %w", err)
		}
		if !isUserAllowed(user) {
			return nil, shaerrors.ErrUserBlocked
		}
	}

	profile, err := s.profile.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrProfileNotFound) {
			return nil, ErrProfileNotFound
		}
		return nil, fmt.Errorf("get profile: %w", err)
	}

	return profile, nil
}

func (s *ProfileService) UpdateProfile(ctx context.Context, params UpdateProfileParams) (*model.Profile, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if s.users != nil {
		user, err := s.users.GetByID(ctx, userID)
		if err != nil {
			return nil, fmt.Errorf("get user for profile update: %w", err)
		}
		if !isUserAllowed(user) {
			return nil, shaerrors.ErrUserBlocked
		}
	}

	repoParams, err := normalizeAndValidateUpdateProfile(params)
	if err != nil {
		return nil, err
	}

	updated, err := s.profile.UpdateByUserID(ctx, userID, repoParams)
	if err != nil {
		if errors.Is(err, repository.ErrProfileNotFound) {
			return nil, ErrProfileNotFound
		}
		return nil, fmt.Errorf("update profile: %w", err)
	}
	return updated, nil
}

const (
	maxDisplayNameLen = 100
	maxAvatarURLLen   = 2048
	minHeightCM       = 30.0
	maxHeightCM       = 300.0
	minIdealWeightKG  = 20.0
	maxIdealWeightKG  = 500.0
	minDailyKcal      = 500
	maxDailyKcal      = 15000
)

var minBirthDate = time.Date(1900, time.January, 1, 0, 0, 0, 0, time.UTC)

func normalizeAndValidateUpdateProfile(params UpdateProfileParams) (repository.UpdateProfileParams, error) {
	var out repository.UpdateProfileParams
	nowUTC := time.Now().UTC()

	if params.DisplayName != nil {
		name := strings.TrimSpace(*params.DisplayName)
		if name == "" {
			return out, fmt.Errorf("%w: display_name cannot be empty", shaerrors.ErrInvalidInput)
		}
		if len([]rune(name)) > maxDisplayNameLen {
			return out, fmt.Errorf("%w: display_name is too long", shaerrors.ErrInvalidInput)
		}
		out.DisplayName = &name
	}

	if params.AvatarURL != nil {
		rawURL := strings.TrimSpace(*params.AvatarURL)
		if rawURL == "" {
			return out, fmt.Errorf("%w: avatar_url cannot be empty", shaerrors.ErrInvalidInput)
		}
		if len(rawURL) > maxAvatarURLLen {
			return out, fmt.Errorf("%w: avatar_url is too long", shaerrors.ErrInvalidInput)
		}
		parsed, err := url.ParseRequestURI(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return out, fmt.Errorf("%w: invalid avatar_url", shaerrors.ErrInvalidInput)
		}
		out.AvatarURL = &rawURL
	}

	if params.BirthDate != nil {
		bd := params.BirthDate.UTC()
		if bd.Before(minBirthDate) || bd.After(nowUTC) {
			return out, fmt.Errorf("%w: invalid birth_date", shaerrors.ErrInvalidInput)
		}
		out.BirthDate = &bd
	}

	if params.Sex != nil {
		sex := model.ProfileSex(strings.ToLower(strings.TrimSpace(string(*params.Sex))))
		if sex != model.SexMale && sex != model.SexFemale {
			return out, fmt.Errorf("%w: invalid sex", shaerrors.ErrInvalidInput)
		}
		out.Sex = &sex
	}

	if params.HeightCM != nil {
		h := *params.HeightCM
		if math.IsNaN(h) || math.IsInf(h, 0) || h < minHeightCM || h > maxHeightCM {
			return out, fmt.Errorf("%w: invalid height_cm", shaerrors.ErrInvalidInput)
		}
		out.HeightCM = &h
	}

	if params.Timezone != nil {
		tz, err := normalizeAndValidateTimezone(params.Timezone)
		if err != nil {
			return out, err
		}
		out.Timezone = tz
	}

	if params.Locale != nil {
		loc, err := normalizeAndValidateLocale(params.Locale)
		if err != nil {
			return out, err
		}
		out.Locale = loc
	}

	if params.DailyKcalTarget != nil {
		kcal := *params.DailyKcalTarget
		if kcal < minDailyKcal || kcal > maxDailyKcal {
			return out, fmt.Errorf("%w: invalid daily_kcal_target", shaerrors.ErrInvalidInput)
		}
		out.DailyKcalTarget = &kcal
	}

	if params.IdealWeightKG != nil {
		w := *params.IdealWeightKG
		if math.IsNaN(w) || math.IsInf(w, 0) || w < minIdealWeightKG || w > maxIdealWeightKG {
			return out, fmt.Errorf("%w: invalid ideal_weight_kg", shaerrors.ErrInvalidInput)
		}
		out.IdealWeightKG = &w
	}

	if params.ActivityLevel != nil {
		lvl := model.ProfileActivityLevel(strings.ToLower(strings.TrimSpace(string(*params.ActivityLevel))))
		if lvl != model.ActivitySedentary &&
			lvl != model.ActivityLight &&
			lvl != model.ActivityModerate &&
			lvl != model.ActivityActive {
			return out, fmt.Errorf("%w: invalid activity_level", shaerrors.ErrInvalidInput)
		}
		out.ActivityLevel = &lvl
	}
	return out, nil
}

var allowedLocales = map[string]struct{}{
	"ru": {},
	"en": {},
}

func normalizeAndValidateTimezone(tz *string) (*string, error) {
	if tz == nil {
		return nil, nil
	}
	clean := strings.TrimSpace(*tz)
	if clean == "" {
		return nil, fmt.Errorf("%w: timezone cannot be empty", shaerrors.ErrInvalidInput)
	}
	if _, err := time.LoadLocation(clean); err != nil {
		return nil, fmt.Errorf("%w: invalid timezone", shaerrors.ErrInvalidInput)
	}
	return &clean, nil
}

func normalizeAndValidateLocale(locale *string) (*string, error) {
	if locale == nil {
		return nil, nil
	}
	clean := strings.ToLower(strings.TrimSpace(*locale))
	if clean == "" {
		return nil, fmt.Errorf("%w: locale cannot be empty", shaerrors.ErrInvalidInput)
	}
	var defaultLang string = "en"
	normalizedTag := strings.ReplaceAll(clean, "_", "-")
	lang := strings.Split(normalizedTag, "-")[0]
	if _, ok := allowedLocales[lang]; !ok {
		return &defaultLang, nil
	}
	return &lang, nil
}
