package http

import (
	"github.com/gin-gonic/gin"

	"github.com/ESKL/plant-care-backend/internal/delivery/http/handlers"
	"github.com/ESKL/plant-care-backend/internal/delivery/http/middleware"
)

func SetupRoutes(
	r *gin.Engine,

	// Handlers
	userHandler *handlers.UserHandler,
	plantLibHandler *handlers.PlantLibraryHandler,
	userPlantHandler *handlers.UserPlantHandler,
	notificationHandler *handlers.NotificationHandler,
) {
	// Public routes
	public := r.Group("/api")
	{
		public.POST("/register", userHandler.Register)
		public.POST("/login", userHandler.Login)
		public.GET("/plants", plantLibHandler.GetAllPlants)
		public.GET("/plants/:id", plantLibHandler.GetPlantByID)
	}

	// Protected routes
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/profile", userHandler.GetProfile)
		protected.PUT("/profile", userHandler.UpdateProfile)
		protected.DELETE("/profile", userHandler.DeleteAccount)

		protected.GET("/my-plants", userPlantHandler.GetUserPlants)
		protected.POST("/my-plants", userPlantHandler.AddPlant)
		protected.PUT("/my-plants/:id", userPlantHandler.UpdateUserPlant)
		protected.DELETE("/my-plants/:id", userPlantHandler.DeleteUserPlant)
		protected.POST("/water-plant/:id", userPlantHandler.WaterPlant)

		protected.GET("/notifications/unread", notificationHandler.GetUnreadNotifications)

	}

	// Admin routes
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware()) // или AdminOnly() если реализовано
	{
		admin.POST("/add-plant", plantLibHandler.AddPlantToLibrary)
		admin.PUT("/plant/:id", plantLibHandler.UpdatePlantInLibrary)
		admin.DELETE("/plant/:id", plantLibHandler.DeletePlantFromLibrary)
	}
}
