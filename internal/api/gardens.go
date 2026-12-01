package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/inthepocket/home-garden-case/internal/model"
	"github.com/inthepocket/home-garden-case/internal/service"
)

// CreateGarden is the request body to create a garden.
type CreateGarden struct {
	GardenName          string   `json:"gardenName" minLength:"1" doc:"Garden name"`
	TotalSurfaceArea    float64  `json:"totalSurfaceArea" minimum:"0" doc:"Total surface area in square meters"`
	LocationDescription *string  `json:"locationDescription,omitempty" nullable:"true"`
	Latitude            *float64 `json:"latitude,omitempty" minimum:"-90" maximum:"90" nullable:"true"`
	Longitude           *float64 `json:"longitude,omitempty" minimum:"-180" maximum:"180" nullable:"true"`
}

// Resolve trims the name and validates cross-field rules.
func (request *CreateGarden) Resolve(_ huma.Context) []error {
	var errs []error
	request.GardenName = strings.TrimSpace(request.GardenName)
	if request.GardenName == "" {
		errs = append(errs, detail("body.gardenName", "Garden name is required", request.GardenName))
	}
	if (request.Latitude == nil) != (request.Longitude == nil) {
		errs = append(errs, detail("body", "Both latitude and longitude must be provided together", nil))
	}
	return errs
}

// UpdateGarden is the request body to update a garden.
type UpdateGarden CreateGarden

// Resolve applies the same rules as CreateGarden.
func (request *UpdateGarden) Resolve(ctx huma.Context) []error {
	return (*CreateGarden)(request).Resolve(ctx)
}

// Garden is a garden as returned by the API.
type Garden struct {
	GardenID            int64    `json:"gardenId"`
	GardenName          string   `json:"gardenName"`
	TotalSurfaceArea    float64  `json:"totalSurfaceArea"`
	LocationDescription *string  `json:"locationDescription" nullable:"true"`
	Latitude            *float64 `json:"latitude" nullable:"true"`
	Longitude           *float64 `json:"longitude" nullable:"true"`
	CreatedAt           string   `json:"createdAt"`
	UpdatedAt           string   `json:"updatedAt"`
}

func toGarden(garden *model.Garden) Garden {
	return Garden{garden.GardenID, garden.GardenName, garden.TotalSurfaceArea, garden.LocationDescription, garden.Latitude, garden.Longitude, garden.CreatedAt, garden.UpdatedAt}
}

func (request CreateGarden) model() model.Garden {
	return model.Garden{GardenName: request.GardenName, TotalSurfaceArea: request.TotalSurfaceArea, LocationDescription: request.LocationDescription, Latitude: request.Latitude, Longitude: request.Longitude}
}

type GardenIDInput struct {
	GardenID int64 `path:"gardenId" minimum:"1" doc:"Garden ID"`
}

type gardenOutput struct{ Body Garden }

func registerGardens(humaAPI huma.API, svc *service.GardenService, log *slog.Logger) {
	huma.Register(humaAPI, huma.Operation{
		OperationID: "get-all-gardens", Method: http.MethodGet, Path: "/gardens",
		Summary: "Get all gardens", Tags: []string{"gardens"}, Errors: []int{500},
	}, func(ctx context.Context, _ *struct{}) (*struct{ Body []Garden }, error) {
		gardens, err := svc.GetAll(ctx)
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		out := make([]Garden, 0, len(gardens))
		for index := range gardens {
			out = append(out, toGarden(&gardens[index]))
		}
		return &struct{ Body []Garden }{out}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "get-garden-by-id", Method: http.MethodGet, Path: "/gardens/{gardenId}",
		Summary: "Get garden by ID", Tags: []string{"gardens"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *GardenIDInput) (*gardenOutput, error) {
		garden, err := svc.GetByID(ctx, in.GardenID)
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &gardenOutput{toGarden(garden)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "create-garden", Method: http.MethodPost, Path: "/gardens", DefaultStatus: http.StatusCreated,
		Summary: "Create garden", Tags: []string{"gardens"}, Errors: []int{400, 500},
	}, func(ctx context.Context, in *struct{ Body CreateGarden }) (*gardenOutput, error) {
		garden, err := svc.Create(ctx, in.Body.model())
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &gardenOutput{toGarden(garden)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "update-garden", Method: http.MethodPut, Path: "/gardens/{gardenId}",
		Summary: "Update garden", Tags: []string{"gardens"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *struct {
		GardenIDInput
		Body UpdateGarden
	}) (*gardenOutput, error) {
		garden, err := svc.Update(ctx, in.GardenID, CreateGarden(in.Body).model())
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &gardenOutput{toGarden(garden)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "delete-garden", Method: http.MethodDelete, Path: "/gardens/{gardenId}", DefaultStatus: http.StatusNoContent,
		Summary: "Delete garden", Tags: []string{"gardens"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *GardenIDInput) (*emptyOutput, error) {
		if err := svc.Delete(ctx, in.GardenID); err != nil {
			return nil, toHTTPError(log, err)
		}
		return &emptyOutput{}, nil
	})
}
