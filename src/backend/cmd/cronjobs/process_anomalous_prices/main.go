//nolint:stylecheck
package process_anomalous_prices

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	anomalousPrices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunProcessAnomalousPricesCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_anomalous_prices.RunProcessAnomalousPricesCron"

	if !cfg.Cron.Jobs.ProcessAnomalousPrices.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing anomalous prices", op)
	}

	logger.Info(ctx, "Cron job started: processing anomalous prices", "op", op)

	configRepo := serviceconfigsvc.NewService(pool)
	svc := anomalousPrices.NewService(pool, configRepo, nil, nil, nil)

	if err := svc.ProcessAnomalousPrices(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: processing anomalous prices", "op", op)

	return nil
}
