package repository

import (
	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/jmoiron/sqlx"
)

type PlantLibraryRepository struct {
	db *sqlx.DB
}

func NewPlantLibraryRepository(db *sqlx.DB) *PlantLibraryRepository {
	return &PlantLibraryRepository{db: db}
}

func (r *PlantLibraryRepository) GetAll() ([]models.PlantLibrary, error) {
	var plants []models.PlantLibrary
	err := r.db.Select(&plants, "SELECT * FROM plant_library")
	return plants, err
}

func (r *PlantLibraryRepository) GetByID(id uint) (*models.PlantLibrary, error) {
	var plant models.PlantLibrary
	err := r.db.Get(&plant, "SELECT * FROM plant_library WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return &plant, nil
}

func (r *PlantLibraryRepository) Create(plant *models.PlantLibrary) error {
	query := `
		INSERT INTO plant_library (name, description, watering_interval, care_difficulty, light_preference, image_url)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`
	return r.db.QueryRow(query,
		plant.Name, plant.Description, plant.WateringInterval, plant.CareDifficulty, plant.LightPreference, plant.ImageURL,
	).Scan(&plant.ID)
}
