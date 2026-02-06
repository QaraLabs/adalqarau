package joint_bidders

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/repository/telemetry"
)

const jointBiddersJobName = "process_frequent_cobidders"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return telemetry.GetLastCompletedJobTime(ctx, r.pool, jointBiddersJobName)
}
