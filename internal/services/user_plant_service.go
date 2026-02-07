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
	plants, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	// Вычисляем DaysUntilWater для каждого растения
	for i := range plants {
		plant := &plants[i]

		libPlant, err := s.libRepo.GetByID(plant.PlantLibraryID)
		if err != nil {
			continue // пропускаем, если не удалось получить растение из библиотеки
		}

		// Вычисляем количество дней до полива
		days := s.calculateDaysUntilWater(plant.LastWateredAt, libPlant.WateringInterval)
		plant.DaysUntilWater = days
	}

	return plants, nil
}

// calculateDaysUntilWater возвращает количество дней до полива
func (s *UserPlantService) calculateDaysUntilWater(lastWatered *time.Time, interval int) int {
	if lastWatered == nil {
		return 0 // или interval, если никогда не поливалось
	}

	nextWaterDate := lastWatered.Add(time.Duration(interval) * 24 * time.Hour)
	daysLeft := int(nextWaterDate.Sub(time.Now()).Hours() / 24)

	if daysLeft < 0 {
		return 0 // если уже пора поливать
	}

	return daysLeft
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

// UpdateUserPlant обновляет растение в личной коллекции
func (s *UserPlantService) UpdateUserPlant(userPlant *models.UserPlant) error {
	return s.repo.Update(userPlant) // нужно добавить в репозиторий
}

// DeleteUserPlant удаляет растение из личной коллекции
func (s *UserPlantService) DeleteUserPlant(id, userID uint) error {
	// Проверим, принадлежит ли растение пользователю
	plant, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if plant.UserID != userID {
		return errors.New("you can only delete your own plants")
	}

	return s.repo.Delete(id)
}
