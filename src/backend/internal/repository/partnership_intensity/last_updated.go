package repository

import (
	"context"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const partnershipIntensityJobName = "process_pairs"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return hatchetrepo.GetLastSucceededRunTime(ctx, partnershipIntensityJobName)
}
