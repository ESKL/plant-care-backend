package services

import (
	"fmt"
	"log"
	"time"

	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/ESKL/plant-care-backend/internal/repository"
)

type WateringNotificationService struct {
	userPlantRepo    *repository.UserPlantRepository
	libRepo          *repository.PlantLibraryRepository
	notificationRepo *repository.NotificationRepository
}

func NewWateringNotificationService(
	userPlantRepo *repository.UserPlantRepository,
	libRepo *repository.PlantLibraryRepository,
	notificationRepo *repository.NotificationRepository,
) *WateringNotificationService {
	return &WateringNotificationService{
		userPlantRepo:    userPlantRepo,
		libRepo:          libRepo,
		notificationRepo: notificationRepo,
	}
}

// CheckForWateringAlerts проверяет, какие растения нуждаются в поливе
func (s *WateringNotificationService) CheckForWateringAlerts() {
	// Получаем все растения пользователей
	userPlants, err := s.userPlantRepo.GetAllWithLastWatered()
	if err != nil {
		log.Printf("Error fetching user plants for watering check: %v", err)
		return
	}

	now := time.Now()

	for _, up := range userPlants {
		// Получаем растение из библиотеки, чтобы узнать интервал полива
		libraryPlant, err := s.libRepo.GetByID(up.PlantLibraryID)
		if err != nil {
			log.Printf("Error fetching library plant for ID %d: %v", up.PlantLibraryID, err)
			continue
		}

		lastWatered := up.LastWateredAt
		if lastWatered == nil {
			// Если растение никогда не поливалось, считаем, что его нужно полить
			s.sendWateringNotification(up.UserID, up.ID, up.CustomName)
			continue
		}

		// Вычисляем, когда следующий полив должен был быть
		nextWaterDate := lastWatered.Add(time.Duration(libraryPlant.WateringInterval) * 24 * time.Hour)

		if now.After(nextWaterDate) {
			s.sendWateringNotification(up.UserID, up.ID, up.CustomName)
		}
	}
}

// sendWateringNotification — сохраняет уведомление в БД
func (s *WateringNotificationService) sendWateringNotification(userID, plantID uint, plantName string) {
	message := fmt.Sprintf("Plant '%s' needs watering!", plantName)

	notification := &models.Notification{
		UserID:      userID,
		UserPlantID: plantID,
		Message:     message,
		Read:        false,
	}

	err := s.notificationRepo.Create(notification)
	if err != nil {
		log.Printf("Failed to create notification for user %d and plant %d: %v", userID, plantID, err)
	} else {
		log.Printf("[NOTIFICATION] Created notification for user %d, plant '%s'", userID, plantName)
	}
}

// StartBackgroundCheck запускает фоновую проверку каждые 24 часа
func (s *WateringNotificationService) StartBackgroundCheck() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	log.Println("Starting background watering notification service...")

	go func() {
		for range ticker.C {
			s.CheckForWateringAlerts()
		}
	}()
}
