package models

import "time"

type Notification struct {
	ID          uint      `json:"id" db:"id"`
	UserID      uint      `json:"user_id" db:"user_id"`
	UserPlantID uint      `json:"user_plant_id" db:"user_plant_id"`
	Message     string    `json:"message" db:"message"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	Read        bool      `json:"read" db:"read"` // флаг прочтения
}
