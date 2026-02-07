package contract_sum_increase

import (
	"context"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/repository/telemetry"
)

const contractSumIncreaseJobName = "process_contract_diff"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return telemetry.GetLastCompletedJobTime(ctx, r.pool, contractSumIncreaseJobName)
}
