// Package model contains the domain types persisted in the database.
package model

// PlantType is the category of a plant.
type PlantType string

// Allowed plant types.
const (
	PlantTypeVegetable PlantType = "vegetable"
	PlantTypeFruit     PlantType = "fruit"
	PlantTypeFlower    PlantType = "flower"
)

// User is a row of the user table.
type User struct {
	UserID       int64
	FirstName    *string
	LastName     *string
	Age          *int64
	EmailAddress string
	CreatedAt    string
	UpdatedAt    string
}

// Garden is a row of the garden table.
type Garden struct {
	GardenID            int64
	GardenName          string
	TotalSurfaceArea    float64
	LocationDescription *string
	Latitude            *float64
	Longitude           *float64
	CreatedAt           string
	UpdatedAt           string
}

// Plant is a row of the plant table.
type Plant struct {
	PlantID             int64
	PlantName           string
	Species             string
	PlantType           PlantType
	PlantationDate      string
	SurfaceAreaRequired float64
	IdealHumidityLevel  float64
	GardenID            int64
	CreatedAt           string
	UpdatedAt           string
}
