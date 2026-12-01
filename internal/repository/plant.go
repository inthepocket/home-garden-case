package repository

import (
	"context"
	"database/sql"

	"github.com/inthepocket/home-garden-case/internal/model"
)

const plantCols = `"plantId","plantName","species","plantType","plantationDate","surfaceAreaRequired","idealHumidityLevel","gardenId","createdAt","updatedAt"`

// PlantRepository accesses the plant table.
type PlantRepository struct{ db *sql.DB }

// NewPlantRepository creates a PlantRepository.
func NewPlantRepository(db *sql.DB) *PlantRepository { return &PlantRepository{db: db} }

func scanPlant(repository scanner) (*model.Plant, error) {
	var plant model.Plant
	if err := repository.Scan(&plant.PlantID, &plant.PlantName, &plant.Species, &plant.PlantType, &plant.PlantationDate, &plant.SurfaceAreaRequired, &plant.IdealHumidityLevel, &plant.GardenID, &plant.CreatedAt, &plant.UpdatedAt); err != nil {
		return nil, err
	}
	return &plant, nil
}

func (repository *PlantRepository) query(ctx context.Context, where string, args ...any) ([]model.Plant, error) {
	rows, err := repository.db.QueryContext(ctx, `SELECT `+plantCols+` FROM "plant" `+where+` ORDER BY "plantId"`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []model.Plant{}
	for rows.Next() {
		plant, err := scanPlant(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *plant)
	}
	return out, rows.Err()
}

// FindAll returns all plants.
func (repository *PlantRepository) FindAll(ctx context.Context) ([]model.Plant, error) {
	return repository.query(ctx, "")
}

// FindByGardenID returns all plants in a garden.
func (repository *PlantRepository) FindByGardenID(ctx context.Context, gardenID int64) ([]model.Plant, error) {
	return repository.query(ctx, `WHERE "gardenId" = ?`, gardenID)
}

// FindByID returns the plant or (nil, nil) when not found.
func (repository *PlantRepository) FindByID(ctx context.Context, id int64) (*model.Plant, error) {
	return orNil(scanPlant(repository.db.QueryRowContext(ctx, `SELECT `+plantCols+` FROM "plant" WHERE "plantId" = ?`, id)))
}

// Create inserts a plant.
func (repository *PlantRepository) Create(ctx context.Context, plant model.Plant) (*model.Plant, error) {
	return scanPlant(repository.db.QueryRowContext(ctx,
		`INSERT INTO "plant" ("plantName","species","plantType","plantationDate","surfaceAreaRequired","idealHumidityLevel","gardenId") VALUES (?,?,?,?,?,?,?) RETURNING `+plantCols,
		plant.PlantName, plant.Species, string(plant.PlantType), plant.PlantationDate, plant.SurfaceAreaRequired, plant.IdealHumidityLevel, plant.GardenID))
}

// Update replaces the mutable fields of a plant.
func (repository *PlantRepository) Update(ctx context.Context, id int64, plant model.Plant) (*model.Plant, error) {
	return scanPlant(repository.db.QueryRowContext(ctx,
		`UPDATE "plant" SET "plantName"=?,"species"=?,"plantType"=?,"plantationDate"=?,"surfaceAreaRequired"=?,"idealHumidityLevel"=?,"gardenId"=?,"updatedAt"=CURRENT_TIMESTAMP WHERE "plantId"=? RETURNING `+plantCols,
		plant.PlantName, plant.Species, string(plant.PlantType), plant.PlantationDate, plant.SurfaceAreaRequired, plant.IdealHumidityLevel, plant.GardenID, id))
}

// Delete removes a plant and reports whether a row was deleted.
func (repository *PlantRepository) Delete(ctx context.Context, id int64) (bool, error) {
	return deleteByID(ctx, repository.db, `DELETE FROM "plant" WHERE "plantId" = ?`, id)
}
