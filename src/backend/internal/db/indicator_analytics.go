package db

import (
	"context"
	"time"
)

func (q *Queries) GetIndicatorAnalyticsLastUpdatedAt(
	ctx context.Context,
	indicator string,
) (*time.Time, error) {
	row := q.db.QueryRow(ctx, `
		SELECT MAX(updated_at)::timestamptz
		FROM analytics_indicators_by_year
		WHERE indicator = $1
	`, indicator)

	var updatedAt *time.Time
	if err := row.Scan(&updatedAt); err != nil {
		return nil, err
	}
	return updatedAt, nil
}
