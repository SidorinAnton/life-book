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
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/meta"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
)

var (
	ErrProfileNotFound    = errors.New("profile not found")
	ErrEmptyProfileUpdate = errors.New("empty profile update")
)

type ProfileStore interface {
	GetByUserID(ctx context.Context, userID uuid.UUID) (*model.Profile, error)
	UpdateByUserID(ctx context.Context, userID uuid.UUID, params repository.UpdateProfileParams) (*model.Profile, error)
}

type ProfileUserReader interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type UpdateProfileParams struct {
	DisplayName     db.Optional[string]
	AvatarURL       db.Optional[string]
	BirthDate       db.Optional[time.Time]
	Sex             db.Optional[model.ProfileSex]
	HeightCM        db.Optional[float64]
	Timezone        db.Optional[string]
	Locale          db.Optional[string]
	DailyKcalTarget db.Optional[int32]
	IdealWeightKG   db.Optional[float64]
	ActivityLevel   db.Optional[model.ProfileActivityLevel]
}

type ProfileService struct {
	profile ProfileStore
	users   ProfileUserReader
}

func NewProfileService(profile ProfileStore, users ProfileUserReader) *ProfileService {
	return &ProfileService{profile: profile, users: users}
}

func (s *ProfileService) GetProfile(ctx context.Context) (*model.Profile, error) {
	userID, err := meta.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	if err := s.checkUserAllowed(ctx, userID); err != nil {
		return nil, err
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

	if err := s.checkUserAllowed(ctx, userID); err != nil {
		return nil, err
	}

	repoParams, err := normalizeAndValidateUpdateProfile(params)
	if err != nil {
		return nil, err
	}

	updated, err := s.profile.UpdateByUserID(ctx, userID, repoParams)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrProfileNotFound):
			return nil, ErrProfileNotFound
		case errors.Is(err, repository.ErrNoProfileFields):
			return nil, ErrEmptyProfileUpdate
		default:
			return nil, fmt.Errorf("update profile: %w", err)
		}
	}
	return updated, nil
}

func (s *ProfileService) checkUserAllowed(ctx context.Context, userID uuid.UUID) error {
	if s.users == nil {
		return nil
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user for profile: %w", err)
	}
	if !isUserAllowed(user) {
		return shaerrors.ErrUserBlocked
	}
	return nil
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
	hasAny := false
	nowUTC := time.Now().UTC()

	if params.DisplayName.Set {
		hasAny = true
		if params.DisplayName.Value == nil {
			return out, fmt.Errorf("%w: display_name cannot be null", shaerrors.ErrInvalidInput)
		}
		name := strings.TrimSpace(*params.DisplayName.Value)
		if name == "" {
			return out, fmt.Errorf("%w: display_name cannot be empty", shaerrors.ErrInvalidInput)
		}
		if len([]rune(name)) > maxDisplayNameLen {
			return out, fmt.Errorf("%w: display_name is too long", shaerrors.ErrInvalidInput)
		}
		out.DisplayName = db.Some(name)
	}

	if params.AvatarURL.Set {
		hasAny = true
		if params.AvatarURL.Value == nil {
			out.AvatarURL = db.Null[string]()
		} else {
			rawURL := strings.TrimSpace(*params.AvatarURL.Value)
			if rawURL == "" {
				// пустую строку трактуем как "стереть аватар"
				out.AvatarURL = db.Null[string]()
			} else {
				if len(rawURL) > maxAvatarURLLen {
					return out, fmt.Errorf("%w: avatar_url is too long", shaerrors.ErrInvalidInput)
				}
				parsed, err := url.ParseRequestURI(rawURL)
				if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
					return out, fmt.Errorf("%w: invalid avatar_url", shaerrors.ErrInvalidInput)
				}
				out.AvatarURL = db.Some(rawURL)
			}
		}
	}

	if params.BirthDate.Set {
		hasAny = true
		if params.BirthDate.Value == nil {
			out.BirthDate = db.Null[time.Time]()
		} else {
			bd := params.BirthDate.Value.UTC()
			if bd.Before(minBirthDate) || bd.After(nowUTC) {
				return out, fmt.Errorf("%w: invalid birth_date", shaerrors.ErrInvalidInput)
			}
			out.BirthDate = db.Some(bd)
		}
	}

	if params.Sex.Set {
		hasAny = true
		if params.Sex.Value == nil {
			out.Sex = db.Null[model.ProfileSex]()
		} else {
			sex := model.ProfileSex(strings.ToLower(strings.TrimSpace(string(*params.Sex.Value))))
			if sex != model.SexMale && sex != model.SexFemale {
				return out, fmt.Errorf("%w: invalid sex", shaerrors.ErrInvalidInput)
			}
			out.Sex = db.Some(sex)
		}
	}

	if params.HeightCM.Set {
		hasAny = true
		if params.HeightCM.Value == nil {
			out.HeightCM = db.Null[float64]()
		} else {
			h := *params.HeightCM.Value
			if math.IsNaN(h) || math.IsInf(h, 0) || h < minHeightCM || h > maxHeightCM {
				return out, fmt.Errorf("%w: invalid height_cm", shaerrors.ErrInvalidInput)
			}
			out.HeightCM = db.Some(h)
		}
	}

	if params.Timezone.Set {
		hasAny = true
		if params.Timezone.Value == nil {
			return out, fmt.Errorf("%w: timezone cannot be null", shaerrors.ErrInvalidInput)
		}
		tz, err := normalizeAndValidateTimezone(params.Timezone.Value)
		if err != nil {
			return out, err
		}
		out.Timezone = db.Some(*tz)
	}

	if params.Locale.Set {
		hasAny = true
		if params.Locale.Value == nil {
			return out, fmt.Errorf("%w: locale cannot be null", shaerrors.ErrInvalidInput)
		}
		loc, err := normalizeAndValidateLocale(params.Locale.Value)
		if err != nil {
			return out, err
		}
		out.Locale = db.Some(*loc)
	}

	if params.DailyKcalTarget.Set {
		hasAny = true
		if params.DailyKcalTarget.Value == nil {
			out.DailyKcalTarget = db.Null[int32]()
		} else {
			kcal := *params.DailyKcalTarget.Value
			if kcal < minDailyKcal || kcal > maxDailyKcal {
				return out, fmt.Errorf("%w: invalid daily_kcal_target", shaerrors.ErrInvalidInput)
			}
			out.DailyKcalTarget = db.Some(kcal)
		}
	}

	if params.IdealWeightKG.Set {
		hasAny = true
		if params.IdealWeightKG.Value == nil {
			out.IdealWeightKG = db.Null[float64]()
		} else {
			w := *params.IdealWeightKG.Value
			if math.IsNaN(w) || math.IsInf(w, 0) || w < minIdealWeightKG || w > maxIdealWeightKG {
				return out, fmt.Errorf("%w: invalid ideal_weight_kg", shaerrors.ErrInvalidInput)
			}
			out.IdealWeightKG = db.Some(w)
		}
	}

	if params.ActivityLevel.Set {
		hasAny = true
		if params.ActivityLevel.Value == nil {
			out.ActivityLevel = db.Null[model.ProfileActivityLevel]()
		} else {
			lvl := model.ProfileActivityLevel(strings.ToLower(strings.TrimSpace(string(*params.ActivityLevel.Value))))
			if lvl != model.ActivitySedentary &&
				lvl != model.ActivityLight &&
				lvl != model.ActivityModerate &&
				lvl != model.ActivityActive {
				return out, fmt.Errorf("%w: invalid activity_level", shaerrors.ErrInvalidInput)
			}
			out.ActivityLevel = db.Some(lvl)
		}
	}

	if !hasAny {
		return out, ErrEmptyProfileUpdate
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
	normalizedTag := strings.ReplaceAll(clean, "_", "-")
	lang := strings.Split(normalizedTag, "-")[0]
	if _, ok := allowedLocales[lang]; !ok {
		defaultLang := "en"
		return &defaultLang, nil
	}
	return &lang, nil
}
