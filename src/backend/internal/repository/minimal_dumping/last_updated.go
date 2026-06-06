package minimal_dumping

import (
	"context"
	"fmt"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const minimalDumpingJobName = "process_minimal_dumping_contracts"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "minimal_dumping.Repository.GetLastUpdatedAt"

	updatedAt, err := hatchetrepo.GetLastSucceededRunTime(ctx, minimalDumpingJobName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return updatedAt, nil
}
