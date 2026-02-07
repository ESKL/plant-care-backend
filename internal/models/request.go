package models

// UserRegisterRequest represents request body for user registration
type UserRegisterRequest struct {
	Username  string `json:"username" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// UserLoginRequest represents request body for login
type UserLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// UserUpdateRequest represents request body for updating profile
type UserUpdateRequest struct {
	Username  string `json:"username"`
	Email     string `json:"email" binding:"omitempty,email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role" binding:"omitempty,oneof=admin user moderator"` // ✅ Можно обновить роль
}

// UserPlantCreateRequest represents request body for adding a plant to user's collection
type UserPlantCreateRequest struct {
	PlantLibraryID uint   `json:"plant_library_id" binding:"required"`
	CustomName     string `json:"custom_name"`
	ImageURL       string `json:"image_url"`
}

// PlantLibraryCreateRequest represents request body for adding a plant to library
type PlantLibraryCreateRequest struct {
	Name             string `json:"name" binding:"required"`
	Description      string `json:"description"`
	WateringInterval int    `json:"watering_interval" binding:"required"`
	CareDifficulty   string `json:"care_difficulty" binding:"required,oneof=easy medium hard"`
	LightPreference  string `json:"light_preference" binding:"required,oneof=sun shade"`
	ImageURL         string `json:"image_url"`
}

// UserPlantUpdateRequest represents request body for updating a plant in user's collection
type UserPlantUpdateRequest struct {
	CustomName string `json:"custom_name"`
	ImageURL   string `json:"image_url"`
}
