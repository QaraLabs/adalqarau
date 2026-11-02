// Package pgconv converts pgx column types that sqlc returns into Go values.
package pgconv

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TimestamptzPtr(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	return new(value.Time)
}
