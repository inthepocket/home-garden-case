package repository

import (
	"context"
	"database/sql"

	"github.com/inthepocket/home-garden-case/internal/model"
)

const gardenCols = `"gardenId","gardenName","totalSurfaceArea","locationDescription","latitude","longitude","createdAt","updatedAt"`

// GardenRepository accesses the garden table.
type GardenRepository struct{ db *sql.DB }

// NewGardenRepository creates a GardenRepository.
func NewGardenRepository(db *sql.DB) *GardenRepository { return &GardenRepository{db: db} }

func scanGarden(row scanner) (*model.Garden, error) {
	var garden model.Garden
	if err := row.Scan(&garden.GardenID, &garden.GardenName, &garden.TotalSurfaceArea, &garden.LocationDescription, &garden.Latitude, &garden.Longitude, &garden.CreatedAt, &garden.UpdatedAt); err != nil {
		return nil, err
	}
	return &garden, nil
}

// FindAll returns all gardens.
func (repository *GardenRepository) FindAll(ctx context.Context) ([]model.Garden, error) {
	rows, err := repository.db.QueryContext(ctx, `SELECT `+gardenCols+` FROM "garden" ORDER BY "gardenId"`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []model.Garden{}
	for rows.Next() {
		garden, err := scanGarden(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *garden)
	}
	return out, rows.Err()
}

// FindByID returns the garden or (nil, nil) when not found.
func (repository *GardenRepository) FindByID(ctx context.Context, id int64) (*model.Garden, error) {
	return orNil(scanGarden(repository.db.QueryRowContext(ctx, `SELECT `+gardenCols+` FROM "garden" WHERE "gardenId" = ?`, id)))
}

// Create inserts a garden.
func (repository *GardenRepository) Create(ctx context.Context, garden model.Garden) (*model.Garden, error) {
	return scanGarden(repository.db.QueryRowContext(ctx,
		`INSERT INTO "garden" ("gardenName","totalSurfaceArea","locationDescription","latitude","longitude") VALUES (?,?,?,?,?) RETURNING `+gardenCols,
		garden.GardenName, garden.TotalSurfaceArea, garden.LocationDescription, garden.Latitude, garden.Longitude))
}

// Update replaces the mutable fields of a garden.
func (repository *GardenRepository) Update(ctx context.Context, id int64, garden model.Garden) (*model.Garden, error) {
	return scanGarden(repository.db.QueryRowContext(ctx,
		`UPDATE "garden" SET "gardenName"=?,"totalSurfaceArea"=?,"locationDescription"=?,"latitude"=?,"longitude"=?,"updatedAt"=CURRENT_TIMESTAMP WHERE "gardenId"=? RETURNING `+gardenCols,
		garden.GardenName, garden.TotalSurfaceArea, garden.LocationDescription, garden.Latitude, garden.Longitude, id))
}

// Delete removes a garden (plants cascade) and reports whether a row was deleted.
func (repository *GardenRepository) Delete(ctx context.Context, id int64) (bool, error) {
	return deleteByID(ctx, repository.db, `DELETE FROM "garden" WHERE "gardenId" = ?`, id)
}
