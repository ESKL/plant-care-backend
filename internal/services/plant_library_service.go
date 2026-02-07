package services

import (
	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/ESKL/plant-care-backend/internal/repository"
)

type PlantLibraryService struct {
	repo *repository.PlantLibraryRepository
}

func NewPlantLibraryService(repo *repository.PlantLibraryRepository) *PlantLibraryService {
	return &PlantLibraryService{repo: repo}
}

func (s *PlantLibraryService) GetAllPlants() ([]models.PlantLibrary, error) {
	return s.repo.GetAll()
}

func (s *PlantLibraryService) GetPlantByID(id uint) (*models.PlantLibrary, error) {
	return s.repo.GetByID(id)
}

func (s *PlantLibraryService) CreatePlant(plant *models.PlantLibrary) error {
	return s.repo.Create(plant)
}

func (s *PlantLibraryService) UpdatePlant(plant *models.PlantLibrary) error {
	return s.repo.Update(plant)
}

func (s *PlantLibraryService) DeletePlant(id uint) error {
	return s.repo.Delete(id)
}
