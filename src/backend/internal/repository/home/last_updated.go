package home

import (
	"context"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/repository/telemetry"
)

const analyticsJobName = "process_analytics"

func (r *Repository) GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return telemetry.GetLastCompletedJobTime(ctx, r.pool, analyticsJobName)
}
