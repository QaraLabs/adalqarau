package contract_fragmentation

import (
	"context"
	"fmt"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const contractFragmentationJobName = "process_contract_fragmentation"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_fragmentation.Repository.GetLastUpdatedAt"

	updatedAt, err := hatchetrepo.GetLastSucceededRunTime(ctx, contractFragmentationJobName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return updatedAt, nil
}
