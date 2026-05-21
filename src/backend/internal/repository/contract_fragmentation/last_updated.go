package contract_fragmentation

import (
	"context"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const contractFragmentationJobName = "process_contract_fragmentation"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return hatchetrepo.GetLastSucceededRunTime(ctx, contractFragmentationJobName)
}
