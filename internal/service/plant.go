package service

import (
	"context"
	"fmt"

	"github.com/inthepocket/home-garden-case/internal/model"
	"github.com/inthepocket/home-garden-case/internal/repository"
)

// PlantService holds plant business rules.
type PlantService struct {
	plants  *repository.PlantRepository
	gardens *repository.GardenRepository
}

// NewPlantService creates a PlantService.
func NewPlantService(plants *repository.PlantRepository, gardens *repository.GardenRepository) *PlantService {
	return &PlantService{plants: plants, gardens: gardens}
}

// GetByID returns a plant or a NotFound error.
func (service *PlantService) GetByID(ctx context.Context, id int64) (*model.Plant, error) {
	plant, err := service.plants.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if plant == nil {
		return nil, notFound(fmt.Sprintf("Plant with ID %d not found", id))
	}
	return plant, nil
}

// GetByGardenID lists plants of a garden. A missing garden is a Validation
// error (kept from the original API).
func (service *PlantService) GetByGardenID(ctx context.Context, gardenID int64) ([]model.Plant, error) {
	garden, err := service.gardens.FindByID(ctx, gardenID)
	if err != nil {
		return nil, err
	}
	if garden == nil {
		return nil, validation(fmt.Sprintf("Garden with ID %d not found", gardenID))
	}
	return service.plants.FindByGardenID(ctx, gardenID)
}

// usedArea sums plant areas in a garden, skipping excludeID.
func (service *PlantService) usedArea(ctx context.Context, gardenID, excludeID int64) (float64, error) {
	plants, err := service.plants.FindByGardenID(ctx, gardenID)
	if err != nil {
		return 0, err
	}
	var sum float64
	for _, plant := range plants {
		if plant.PlantID != excludeID {
			sum += plant.SurfaceAreaRequired
		}
	}
	return sum, nil
}

// Create creates a plant, enforcing garden existence and surface area.
func (service *PlantService) Create(ctx context.Context, in model.Plant) (*model.Plant, error) {
	garden, err := service.gardens.FindByID(ctx, in.GardenID)
	if err != nil {
		return nil, err
	}
	if garden == nil {
		return nil, notFound(fmt.Sprintf("Garden with ID %d not found", in.GardenID))
	}
	used, err := service.usedArea(ctx, in.GardenID, 0)
	if err != nil {
		return nil, err
	}
	total := used + in.SurfaceAreaRequired
	if total > garden.TotalSurfaceArea {
		return nil, validation(fmt.Sprintf("Cannot add plant: total surface area required (%sm²) would exceed garden's total surface area (%sm²)", num(total), num(garden.TotalSurfaceArea)))
	}
	return service.plants.Create(ctx, in)
}

// Update updates a plant. in.GardenID == 0 means "keep the current garden".
func (service *PlantService) Update(ctx context.Context, id int64, in model.Plant) (*model.Plant, error) {
	existing, err := service.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.GardenID == 0 {
		in.GardenID = existing.GardenID
	}
	garden, err := service.gardens.FindByID(ctx, in.GardenID)
	if err != nil {
		return nil, err
	}
	if garden == nil {
		return nil, validation(fmt.Sprintf("Garden with ID %d not found", in.GardenID))
	}
	used, err := service.usedArea(ctx, in.GardenID, id)
	if err != nil {
		return nil, err
	}
	total := used + in.SurfaceAreaRequired
	if total > garden.TotalSurfaceArea {
		return nil, validation(fmt.Sprintf("Cannot update plant: total surface area required (%sm²) would exceed garden's total surface area (%sm²)", num(total), num(garden.TotalSurfaceArea)))
	}
	return service.plants.Update(ctx, id, in)
}

// Delete removes a plant or returns NotFound.
func (service *PlantService) Delete(ctx context.Context, id int64) error {
	if _, err := service.GetByID(ctx, id); err != nil {
		return err
	}
	ok, err := service.plants.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("failed to delete plant with ID %d", id)
	}
	return nil
}
