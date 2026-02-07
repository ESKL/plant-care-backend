package repository

import (
	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/jmoiron/sqlx"
)

type NotificationRepository struct {
	db *sqlx.DB
}

func NewNotificationRepository(db *sqlx.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(notification *models.Notification) error {
	query := `
		INSERT INTO notifications (user_id, user_plant_id, message, read)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	return r.db.QueryRow(query, notification.UserID, notification.UserPlantID, notification.Message, notification.Read).
		Scan(&notification.ID, &notification.CreatedAt)
}

func (r *NotificationRepository) GetUnreadByUserID(userID uint) ([]models.Notification, error) {
	var notifications []models.Notification
	err := r.db.Select(&notifications, "SELECT * FROM notifications WHERE user_id = $1 AND read = false ORDER BY created_at DESC", userID)
	return notifications, err
}
