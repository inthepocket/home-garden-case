// Package repository implements database access for each table.
package repository

import (
	"context"
	"database/sql"
	"errors"
)

type scanner interface{ Scan(dest ...any) error }

func orNil[T any](value *T, err error) (*T, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return value, err
}

func deleteByID(ctx context.Context, db *sql.DB, query string, id int64) (bool, error) {
	res, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return false, err
	}
	rowsAffected, err := res.RowsAffected()
	return rowsAffected > 0, err
}
