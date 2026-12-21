package model

import (
	"time"

	"github.com/google/uuid"
)

type SystemTagSlug string

const (
	SystemTagHealth        SystemTagSlug = "health"        // Здоровье
	SystemTagDevelopment   SystemTagSlug = "development"   // Развитие
	SystemTagFinances      SystemTagSlug = "finances"      // Финансы
	SystemTagRelationships SystemTagSlug = "relationships" // Отношения
	SystemTagDailyLife     SystemTagSlug = "daily-life"    // Быт
	SystemTagCreativity    SystemTagSlug = "creativity"    // Творчество
	SystemTagCareer        SystemTagSlug = "career"        // Карьера
)

type Tag struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	Color     *string    `json:"color,omitempty"`
	Icon      *string    `json:"icon,omitempty"`
	ParentID  *uuid.UUID `json:"parent_id,omitempty"`
	IsSystem  bool       `json:"is_system"`
	SortOrder int32      `json:"sort_order"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}


