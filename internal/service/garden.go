package service

import (
	"context"
	"fmt"

	"github.com/inthepocket/home-garden-case/internal/model"
	"github.com/inthepocket/home-garden-case/internal/repository"
)

// GardenService holds garden business rules.
type GardenService struct{ repo *repository.GardenRepository }

// NewGardenService creates a GardenService.
func NewGardenService(repo *repository.GardenRepository) *GardenService {
	return &GardenService{repo: repo}
}

// GetAll returns all gardens.
func (service *GardenService) GetAll(ctx context.Context) ([]model.Garden, error) {
	return service.repo.FindAll(ctx)
}

// GetByID returns a garden or a NotFound error.
func (service *GardenService) GetByID(ctx context.Context, id int64) (*model.Garden, error) {
	garden, err := service.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if garden == nil {
		return nil, notFound(fmt.Sprintf("Garden with ID %d not found", id))
	}
	return garden, nil
}

// Create creates a garden.
func (service *GardenService) Create(ctx context.Context, in model.Garden) (*model.Garden, error) {
	return service.repo.Create(ctx, in)
}

// Update updates a garden or returns NotFound.
func (service *GardenService) Update(ctx context.Context, id int64, in model.Garden) (*model.Garden, error) {
	if _, err := service.GetByID(ctx, id); err != nil {
		return nil, err
	}
	return service.repo.Update(ctx, id, in)
}

// Delete removes a garden or returns NotFound.
func (service *GardenService) Delete(ctx context.Context, id int64) error {
	if _, err := service.GetByID(ctx, id); err != nil {
		return err
	}
	ok, err := service.repo.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("failed to delete garden with ID %d", id)
	}
	return nil
}
