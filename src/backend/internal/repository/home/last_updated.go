package home

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

func (r *Repository) GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "home.Repository.GetAnalyticsLastUpdatedAt"

	updatedAt, err := r.queries.GetAnalyticsLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sqlcutil.TimestamptzPtr(updatedAt), nil
}
