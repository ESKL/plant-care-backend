package handlers

import (
	"net/http"
	"strconv"

	"github.com/ESKL/plant-care-backend/internal/models"
	"github.com/ESKL/plant-care-backend/internal/services"
	"github.com/gin-gonic/gin"
)

type PlantLibraryHandler struct {
	service *services.PlantLibraryService
}

func NewPlantLibraryHandler(service *services.PlantLibraryService) *PlantLibraryHandler {
	return &PlantLibraryHandler{service: service}
}

// GetAllPlants godoc
// @Summary Get all plants from library
// @Description Get list of all plants available in the library
// @Tags plants
// @Produce json
// @Success 200 {array} models.PlantLibrary
// @Failure 500 {object} map[string]string
// @Router /plants [get]
func (h *PlantLibraryHandler) GetAllPlants(c *gin.Context) {
	plants, err := h.service.GetAllPlants()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch plants"})
		return
	}

	c.JSON(http.StatusOK, plants)
}

// GetPlantByID godoc
// @Summary Get plant by ID
// @Description Get a specific plant from the library by its ID
// @Tags plants
// @Produce json
// @Param id path int true "Plant ID"
// @Success 200 {object} models.PlantLibrary
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /plants/{id} [get]
func (h *PlantLibraryHandler) GetPlantByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	plant, err := h.service.GetPlantByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Plant not found"})
		return
	}

	c.JSON(http.StatusOK, plant)
}

// AddPlantToLibrary godoc
// @Summary Add a plant to library
// @Description Add a new plant to the public library
// @Tags admin
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param plant body models.PlantLibraryCreateRequest true "Plant data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /admin/add-plant [post]
func (h *PlantLibraryHandler) AddPlantToLibrary(c *gin.Context) {
	var input models.PlantLibraryCreateRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	plant := &models.PlantLibrary{
		Name:             input.Name,
		Description:      input.Description,
		WateringInterval: input.WateringInterval,
		CareDifficulty:   input.CareDifficulty,
		LightPreference:  input.LightPreference,
		ImageURL:         input.ImageURL,
	}

	err := h.service.CreatePlant(plant)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not add plant"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Plant added", "id": plant.ID})
}
