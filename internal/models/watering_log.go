package models

import (
	"time"
)

type WateringLog struct {
	ID          uint      `json:"id" db:"id"`
	UserPlantID uint      `json:"user_plant_id" db:"user_plant_id"`
	WateredAt   time.Time `json:"watered_at" db:"watered_at"`
	Note        string    `json:"note,omitempty" db:"note"` // Комментарий (опционально)
}
