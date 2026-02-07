package models

import (
	"time"
)

type UserPlant struct {
	ID             uint       `json:"id" db:"id"`
	UserID         uint       `json:"user_id" db:"user_id"`
	PlantLibraryID uint       `json:"plant_library_id" db:"plant_library_id"`
	CustomName     string     `json:"custom_name" db:"custom_name"` // Пользовательское имя растения
	ImageURL       string     `json:"image_url,omitempty" db:"image_url"`
	LastWateredAt  *time.Time `json:"last_watered_at,omitempty" db:"last_watered_at"` // Последний полив
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	DaysUntilWater int        `json:"days_until_water,omitempty" db:"-"`
}
