package services

import (
	"errors"
	"time"

	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/ESKL/plant-care-backend/internal/repository"
)

type UserPlantService struct {
	repo    *repository.UserPlantRepository
	libRepo *repository.PlantLibraryRepository
	logRepo *repository.WateringLogRepository
}

func NewUserPlantService(
	repo *repository.UserPlantRepository,
	libRepo *repository.PlantLibraryRepository,
	logRepo *repository.WateringLogRepository,
) *UserPlantService {
	return &UserPlantService{
		repo:    repo,
		libRepo: libRepo,
		logRepo: logRepo,
	}
}

func (s *UserPlantService) AddPlantToUserCollection(userPlant *models.UserPlant) error {
	// Проверим, существует ли растение в библиотеке
	_, err := s.libRepo.GetByID(userPlant.PlantLibraryID)
	if err != nil {
		return errors.New("plant not found in library")
	}

	return s.repo.Create(userPlant)
}

func (s *UserPlantService) GetUserPlants(userID uint) ([]models.UserPlant, error) {
	return s.repo.GetByUserID(userID)
}

func (s *UserPlantService) WaterPlant(userPlantID uint) error {
	now := time.Now()
	err := s.repo.UpdateLastWatered(userPlantID, now)
	if err != nil {
		return err
	}

	logEntry := &models.WateringLog{
		UserPlantID: userPlantID,
		WateredAt:   now,
	}
	return s.logRepo.Create(logEntry)
}
