package repository

import (
	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/jmoiron/sqlx"
)

type WateringLogRepository struct {
	db *sqlx.DB
}

func NewWateringLogRepository(db *sqlx.DB) *WateringLogRepository {
	return &WateringLogRepository{db: db}
}

func (r *WateringLogRepository) Create(log *models.WateringLog) error {
	query := `
		INSERT INTO watering_logs (user_plant_id, watered_at, note)
		VALUES ($1, $2, $3)
		RETURNING id`
	return r.db.QueryRow(query, log.UserPlantID, log.WateredAt, log.Note).Scan(&log.ID)
}

func (r *WateringLogRepository) GetByUserPlantID(userPlantID uint) ([]models.WateringLog, error) {
	var logs []models.WateringLog
	err := r.db.Select(&logs, "SELECT * FROM watering_logs WHERE user_plant_id = $1 ORDER BY watered_at DESC", userPlantID)
	return logs, err
}
