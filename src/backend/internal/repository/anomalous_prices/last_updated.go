package anomalous_prices

import (
	"context"
	"fmt"
	"time"

	hatchetrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/hatchet"
)

const anomalousPricesJobName = "process_anomalous_prices"

func (r *Repository) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "anomalous_prices.Repository.GetLastUpdatedAt"

	updatedAt, err := hatchetrepo.GetLastSucceededRunTime(ctx, anomalousPricesJobName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return updatedAt, nil
}
