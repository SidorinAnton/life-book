package model

import (
	"time"

	"github.com/google/uuid"
)

type EntityType string

const (
	EntityTypeGoal        EntityType = "goal"
	EntityTypeHabit       EntityType = "habit"
	EntityTypeNote        EntityType = "note"
	EntityTypeTask        EntityType = "task"
	EntityTypeFoodEntry   EntityType = "food_entry"
	EntityTypeWorkout     EntityType = "workout"
	EntityTypeTransaction EntityType = "transaction"
	EntityTypeLabResult   EntityType = "lab_result"
)

type EntityTag struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	TagID      uuid.UUID  `json:"tag_id"`
	EntityType EntityType `json:"entity_type"`
	EntityID   uuid.UUID  `json:"entity_id"`
	CreatedAt  time.Time  `json:"created_at"`
}
