package models

type PlantLibrary struct {
	ID               uint   `json:"id" db:"id"`
	Name             string `json:"name" db:"name"`
	Description      string `json:"description" db:"description"`
	WateringInterval int    `json:"watering_interval" db:"watering_interval"` // Интервал полива в днях
	CareDifficulty   string `json:"care_difficulty" db:"care_difficulty"`     // easy, medium, hard
	LightPreference  string `json:"light_preference" db:"light_preference"`   // sun, shade
	ImageURL         string `json:"image_url,omitempty" db:"image_url"`
}
