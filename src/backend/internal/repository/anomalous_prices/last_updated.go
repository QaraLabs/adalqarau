package anomalous_prices

import (
	"context"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const anomalousPricesJobName = "process_anomalous_prices"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return hatchetrepo.GetLastSucceededRunTime(ctx, anomalousPricesJobName)
}
