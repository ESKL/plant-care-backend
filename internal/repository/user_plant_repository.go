package repository

import (
	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/jmoiron/sqlx"
)

type UserPlantRepository struct {
	db *sqlx.DB
}

func NewUserPlantRepository(db *sqlx.DB) *UserPlantRepository {
	return &UserPlantRepository{db: db}
}

func (r *UserPlantRepository) Create(userPlant *models.UserPlant) error {
	query := `
		INSERT INTO user_plants (user_id, plant_library_id, custom_name, image_url, last_watered_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`
	return r.db.QueryRow(query,
		userPlant.UserID,
		userPlant.PlantLibraryID,
		userPlant.CustomName,
		userPlant.ImageURL,
		userPlant.LastWateredAt,
	).Scan(&userPlant.ID, &userPlant.CreatedAt)
}

func (r *UserPlantRepository) GetByUserID(userID uint) ([]models.UserPlant, error) {
	var userPlants []models.UserPlant
	err := r.db.Select(&userPlants, "SELECT * FROM user_plants WHERE user_id = $1", userID)
	return userPlants, err
}

func (r *UserPlantRepository) UpdateLastWatered(id uint, wateredAt interface{}) error {
	query := "UPDATE user_plants SET last_watered_at = $1 WHERE id = $2"
	_, err := r.db.Exec(query, wateredAt, id)
	return err
}

// GetAllWithLastWatered возвращает все растения пользователей с датой последнего полива
func (r *UserPlantRepository) GetAllWithLastWatered() ([]models.UserPlant, error) {
	var userPlants []models.UserPlant
	err := r.db.Select(&userPlants, "SELECT * FROM user_plants")
	return userPlants, err
}
