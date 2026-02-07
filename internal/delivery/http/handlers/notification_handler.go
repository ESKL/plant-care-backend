package handlers

import (
	"net/http"

	"github.com/ESKL/plant-care-backend/internal/services"
	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	service *services.NotificationService
}

func NewNotificationHandler(service *services.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

// GetUnreadNotifications godoc
// @Summary Get unread notifications
// @Description Get all unread notifications for the authenticated user
// @Tags notifications
// @Security BearerAuth
// @Produce json
// @Success 200 {array} models.Notification
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /notifications/unread [get]
func (h *NotificationHandler) GetUnreadNotifications(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := userID.(uint)

	notifications, err := h.service.GetUnreadByUserID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch notifications"})
		return
	}

	c.JSON(http.StatusOK, notifications)
}
