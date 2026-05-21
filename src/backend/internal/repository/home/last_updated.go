package home

import (
	"context"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const analyticsJobName = "process_analytics"

func (r *Repository) GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return hatchetrepo.GetLastSucceededRunTime(ctx, analyticsJobName)
}
