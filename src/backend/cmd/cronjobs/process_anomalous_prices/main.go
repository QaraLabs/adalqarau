package process_anomalous_prices

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	anomalousrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	anomalousPrices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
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

	anomalousRepo := anomalousrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	svc := anomalousPrices.NewService(anomalousRepo, configRepo, nil, nil, nil)

	if err := svc.ProcessAnomalousPrices(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: processing anomalous prices", "op", op)

	return nil
}
