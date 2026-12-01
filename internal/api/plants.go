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

// CreatePlant is the request body to create a plant.
type CreatePlant struct {
	PlantName           string  `json:"plantName" minLength:"1"`
	Species             string  `json:"species" minLength:"1"`
	PlantType           string  `json:"plantType" enum:"vegetable,fruit,flower"`
	PlantationDate      string  `json:"plantationDate" format:"date-time"`
	SurfaceAreaRequired float64 `json:"surfaceAreaRequired" minimum:"0" doc:"Surface area in square meters"`
	IdealHumidityLevel  float64 `json:"idealHumidityLevel" minimum:"0" maximum:"100"`
	GardenID            int64   `json:"gardenId" minimum:"1"`
}

// Resolve trims the text fields.
func (request *CreatePlant) Resolve(_ huma.Context) []error {
	request.PlantName = strings.TrimSpace(request.PlantName)
	request.Species = strings.TrimSpace(request.Species)
	return nil
}

// UpdatePlant is the request body to update a plant; gardenId is optional.
type UpdatePlant struct {
	PlantName           string  `json:"plantName" minLength:"1"`
	Species             string  `json:"species" minLength:"1"`
	PlantType           string  `json:"plantType" enum:"vegetable,fruit,flower"`
	PlantationDate      string  `json:"plantationDate" format:"date-time"`
	SurfaceAreaRequired float64 `json:"surfaceAreaRequired" minimum:"0" doc:"Surface area in square meters"`
	IdealHumidityLevel  float64 `json:"idealHumidityLevel" minimum:"0" maximum:"100"`
	GardenID            *int64  `json:"gardenId,omitempty" minimum:"1"`
}

// Resolve trims the text fields.
func (request *UpdatePlant) Resolve(_ huma.Context) []error {
	request.PlantName = strings.TrimSpace(request.PlantName)
	request.Species = strings.TrimSpace(request.Species)
	return nil
}

// Plant is a plant as returned by the API.
type Plant struct {
	PlantID             int64   `json:"plantId"`
	PlantName           string  `json:"plantName"`
	Species             string  `json:"species"`
	PlantType           string  `json:"plantType" enum:"vegetable,fruit,flower"`
	PlantationDate      string  `json:"plantationDate"`
	SurfaceAreaRequired float64 `json:"surfaceAreaRequired"`
	IdealHumidityLevel  float64 `json:"idealHumidityLevel"`
	GardenID            int64   `json:"gardenId"`
	CreatedAt           string  `json:"createdAt"`
	UpdatedAt           string  `json:"updatedAt"`
}

func toPlant(plant *model.Plant) Plant {
	return Plant{plant.PlantID, plant.PlantName, plant.Species, string(plant.PlantType), plant.PlantationDate, plant.SurfaceAreaRequired, plant.IdealHumidityLevel, plant.GardenID, plant.CreatedAt, plant.UpdatedAt}
}

type PlantIDInput struct {
	PlantID int64 `path:"plantId" minimum:"1" doc:"Plant ID"`
}

type plantOutput struct{ Body Plant }

func registerPlants(humaAPI huma.API, svc *service.PlantService, log *slog.Logger) {
	huma.Register(humaAPI, huma.Operation{
		OperationID: "get-plant-by-id", Method: http.MethodGet, Path: "/plants/{plantId}",
		Summary: "Get plant by ID", Tags: []string{"plants"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *PlantIDInput) (*plantOutput, error) {
		plant, err := svc.GetByID(ctx, in.PlantID)
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &plantOutput{toPlant(plant)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "get-plants-by-garden", Method: http.MethodGet, Path: "/plants/garden/{gardenId}",
		Summary: "Get all plants in specific garden", Tags: []string{"plants"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *GardenIDInput) (*struct{ Body []Plant }, error) {
		plants, err := svc.GetByGardenID(ctx, in.GardenID)
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		out := make([]Plant, 0, len(plants))
		for index := range plants {
			out = append(out, toPlant(&plants[index]))
		}
		return &struct{ Body []Plant }{out}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "create-plant", Method: http.MethodPost, Path: "/plants", DefaultStatus: http.StatusCreated,
		Summary: "Create plant", Tags: []string{"plants"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *struct{ Body CreatePlant }) (*plantOutput, error) {
		body := in.Body
		plant, err := svc.Create(ctx, model.Plant{
			PlantName: body.PlantName, Species: body.Species, PlantType: model.PlantType(body.PlantType),
			PlantationDate: body.PlantationDate, SurfaceAreaRequired: body.SurfaceAreaRequired,
			IdealHumidityLevel: body.IdealHumidityLevel, GardenID: body.GardenID,
		})
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &plantOutput{toPlant(plant)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "update-plant", Method: http.MethodPut, Path: "/plants/{plantId}",
		Summary: "Update plant", Tags: []string{"plants"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *struct {
		PlantIDInput
		Body UpdatePlant
	}) (*plantOutput, error) {
		body := in.Body
		plantModel := model.Plant{
			PlantName: body.PlantName, Species: body.Species, PlantType: model.PlantType(body.PlantType),
			PlantationDate: body.PlantationDate, SurfaceAreaRequired: body.SurfaceAreaRequired,
			IdealHumidityLevel: body.IdealHumidityLevel,
		}
		if body.GardenID != nil {
			plantModel.GardenID = *body.GardenID
		}
		plant, err := svc.Update(ctx, in.PlantID, plantModel)
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &plantOutput{toPlant(plant)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "delete-plant", Method: http.MethodDelete, Path: "/plants/{plantId}", DefaultStatus: http.StatusNoContent,
		Summary: "Delete plant", Tags: []string{"plants"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *PlantIDInput) (*emptyOutput, error) {
		if err := svc.Delete(ctx, in.PlantID); err != nil {
			return nil, toHTTPError(log, err)
		}
		return &emptyOutput{}, nil
	})
}
