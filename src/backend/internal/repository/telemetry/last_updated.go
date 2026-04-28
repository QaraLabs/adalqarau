package telemetry

import (
	"context"
	"errors"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetLastCompletedJobTime(
	ctx context.Context,
	pool *pgxpool.Pool,
	jobName string,
) (*time.Time, error) {
	endTime, err := db.New(pool).GetLastCompletedJobTime(ctx, jobName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			zero := time.Time{}
			return &zero, nil
		}
		return nil, err
	}
	if !endTime.Valid {
		zero := time.Time{}
		return &zero, nil
	}
	return &endTime.Time, nil
}
