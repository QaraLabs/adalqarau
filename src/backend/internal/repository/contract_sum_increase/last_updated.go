package contract_sum_increase

import (
	"context"
	"fmt"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const contractSumIncreaseJobName = "process_contract_diff"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_sum_increase.Repository.GetLastUpdatedAt"

	updatedAt, err := hatchetrepo.GetLastSucceededRunTime(ctx, contractSumIncreaseJobName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return updatedAt, nil
}
