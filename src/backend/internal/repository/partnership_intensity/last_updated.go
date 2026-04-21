package repository

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/telemetry"
)

const partnershipIntensityJobName = "process_pairs"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return telemetry.GetLastCompletedJobTime(ctx, r.pool, partnershipIntensityJobName)
}
