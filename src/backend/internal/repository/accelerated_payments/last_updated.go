package repository

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/telemetry"
)

const acceleratedPaymentsJobName = "process_problematic_contracts"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return telemetry.GetLastCompletedJobTime(ctx, r.pool, acceleratedPaymentsJobName)
}
