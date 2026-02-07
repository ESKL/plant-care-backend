package handlers

import (
	"net/http"
	"strconv"

	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/ESKL/plant-care-backend/internal/services"
	"github.com/gin-gonic/gin"
)

type UserPlantHandler struct {
	service *services.UserPlantService
}

func NewUserPlantHandler(service *services.UserPlantService) *UserPlantHandler {
	return &UserPlantHandler{service: service}
}

// AddPlant godoc
// @Summary Add plant to user's collection
// @Description Add a plant from library to user's personal collection
// @Tags user-plants
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param plant body models.UserPlantCreateRequest true "Plant data"
// @Success 201 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /my-plants [post]
func (h *UserPlantHandler) AddPlant(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := userID.(uint)

	var input models.UserPlantCreateRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userPlant := &models.UserPlant{
		UserID:         id,
		PlantLibraryID: input.PlantLibraryID,
		CustomName:     input.CustomName,
		ImageURL:       input.ImageURL,
	}

	err := h.service.AddPlantToUserCollection(userPlant)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Plant added", "id": userPlant.ID})
}

// GetUserPlants godoc
// @Summary Get user's plants
// @Description Get list of plants in user's collection
// @Tags user-plants
// @Security BearerAuth
// @Produce json
// @Success 200 {array} models.UserPlant
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /my-plants [get]
func (h *UserPlantHandler) GetUserPlants(c *gin.Context) {
	userID, _ := c.Get("user_id")
	id, _ := userID.(uint)

	plants, err := h.service.GetUserPlants(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch user plants"})
		return
	}

	c.JSON(http.StatusOK, plants)
}

// WaterPlant godoc
// @Summary Water a plant
// @Description Mark a plant as watered and log the action
// @Tags user-plants
// @Security BearerAuth
// @Produce json
// @Param id path int true "User Plant ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /water-plant/{id} [post]
func (h *UserPlantHandler) WaterPlant(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	err = h.service.WaterPlant(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not water plant"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plant watered"})
}
