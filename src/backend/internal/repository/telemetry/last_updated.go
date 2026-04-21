package telemetry

import (
	"context"
	"errors"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/jackc/pgx/v5"
)

func GetLastCompletedJobTime(
	ctx context.Context,
	pool database.DBPool,
	jobName string,
) (*time.Time, error) {
	query := `
		SELECT end_time
		FROM job_telemetry
		WHERE job_name = $1 AND status = 'completed'
		ORDER BY end_time DESC
		LIMIT 1
	`

	var endTime time.Time
	if err := pool.QueryRow(ctx, query, jobName).Scan(&endTime); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			zero := time.Time{}
			return &zero, nil
		}
		return nil, err
	}
	return &endTime, nil
}
