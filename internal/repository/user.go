package repository

import (
	"context"
	"database/sql"

	"github.com/inthepocket/home-garden-case/internal/model"
)

const userCols = `"userId","firstName","lastName","age","emailAddress","createdAt","updatedAt"`

// UserRepository accesses the user table.
type UserRepository struct{ db *sql.DB }

// NewUserRepository creates a UserRepository.
func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

func scanUser(row scanner) (*model.User, error) {
	var user model.User
	if err := row.Scan(&user.UserID, &user.FirstName, &user.LastName, &user.Age, &user.EmailAddress, &user.CreatedAt, &user.UpdatedAt); err != nil {
		return nil, err
	}
	return &user, nil
}

// FindAll returns all users.
func (repository *UserRepository) FindAll(ctx context.Context) ([]model.User, error) {
	rows, err := repository.db.QueryContext(ctx, `SELECT `+userCols+` FROM "user" ORDER BY "userId"`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []model.User{}
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *user)
	}
	return out, rows.Err()
}

// FindByID returns the user or (nil, nil) when not found.
func (repository *UserRepository) FindByID(ctx context.Context, id int64) (*model.User, error) {
	return orNil(scanUser(repository.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM "user" WHERE "userId" = ?`, id)))
}

// FindByEmail returns the user or (nil, nil) when not found.
func (repository *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	return orNil(scanUser(repository.db.QueryRowContext(ctx, `SELECT `+userCols+` FROM "user" WHERE "emailAddress" = ?`, email)))
}

// Create inserts a user.
func (repository *UserRepository) Create(ctx context.Context, user model.User) (*model.User, error) {
	return scanUser(repository.db.QueryRowContext(ctx,
		`INSERT INTO "user" ("firstName","lastName","age","emailAddress") VALUES (?,?,?,?) RETURNING `+userCols,
		user.FirstName, user.LastName, user.Age, user.EmailAddress))
}

// Update replaces the mutable fields of a user.
func (repository *UserRepository) Update(ctx context.Context, id int64, user model.User) (*model.User, error) {
	return scanUser(repository.db.QueryRowContext(ctx,
		`UPDATE "user" SET "firstName"=?,"lastName"=?,"age"=?,"emailAddress"=?,"updatedAt"=CURRENT_TIMESTAMP WHERE "userId"=? RETURNING `+userCols,
		user.FirstName, user.LastName, user.Age, user.EmailAddress, id))
}

// Delete removes a user and reports whether a row was deleted.
func (repository *UserRepository) Delete(ctx context.Context, id int64) (bool, error) {
	return deleteByID(ctx, repository.db, `DELETE FROM "user" WHERE "userId" = ?`, id)
}
