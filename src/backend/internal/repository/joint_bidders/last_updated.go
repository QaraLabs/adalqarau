package joint_bidders

import (
	"context"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const jointBiddersJobName = "process_frequent_cobidders_triples"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return hatchetrepo.GetLastSucceededRunTime(ctx, jointBiddersJobName)
}
