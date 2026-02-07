package services

import (
	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/ESKL/plant-care-backend/internal/repository"
)

type NotificationService struct {
	repo *repository.NotificationRepository
}

func NewNotificationService(repo *repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

func (s *NotificationService) CreateNotification(notification *models.Notification) error {
	return s.repo.Create(notification)
}

func (s *NotificationService) GetUnreadByUserID(userID uint) ([]models.Notification, error) {
	return s.repo.GetUnreadByUserID(userID)
}
