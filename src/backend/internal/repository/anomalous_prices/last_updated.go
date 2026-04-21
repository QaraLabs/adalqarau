package anomalous_prices

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/telemetry"
)

const anomalousPricesJobName = "process_anomalous_prices"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return telemetry.GetLastCompletedJobTime(ctx, r.pool, anomalousPricesJobName)
}
