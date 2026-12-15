package model

import (
	"time"

	"github.com/google/uuid"
)

type ProfileSex string

const (
	SexMale   ProfileSex = "male"
	SexFemale ProfileSex = "female"
)

type ProfileActivityLevel string

const (
	ActivitySedentary ProfileActivityLevel = "sedentary" // сидячий образ жизни
	ActivityLight     ProfileActivityLevel = "light"     // лёгкая активность
	ActivityModerate  ProfileActivityLevel = "moderate"  // умеренная активность
	ActivityActive    ProfileActivityLevel = "active"    // высокая активность
)

type Profile struct {
	ID              uuid.UUID             `json:"id"`
	UserID          uuid.UUID             `json:"user_id"`
	DisplayName     string                `json:"display_name"`
	AvatarURL       *string               `json:"avatar_url,omitempty"`
	BirthDate       *time.Time            `json:"birth_date,omitempty"`
	Sex             *ProfileSex           `json:"sex,omitempty"`
	HeightCM        *float64              `json:"height_cm,omitempty"`
	Timezone        string                `json:"timezone"`
	Locale          string                `json:"locale"`
	DailyKcalTarget *int32                `json:"daily_kcal_target,omitempty"`
	IdealWeightKG   *float64              `json:"ideal_weight_kg,omitempty"`
	ActivityLevel   *ProfileActivityLevel `json:"activity_level,omitempty"`
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
}
