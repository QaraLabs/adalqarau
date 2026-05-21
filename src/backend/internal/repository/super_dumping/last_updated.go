package super_dumping

import (
	"context"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const superDumpingJobName = "process_dumping_contracts"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return hatchetrepo.GetLastSucceededRunTime(ctx, superDumpingJobName)
}
