package home

import (
	"context"
	"fmt"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const analyticsJobName = "process_analytics"

func (r *Repository) GetAnalyticsLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "home.Repository.GetAnalyticsLastUpdatedAt"

	updatedAt, err := hatchetrepo.GetLastSucceededRunTime(ctx, analyticsJobName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return updatedAt, nil
}
