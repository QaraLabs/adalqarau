package process_anomalous_prices

import (
	"context"

	"github.com/DACA-Project/daca/src/backend/config"
	anomalousrepo "github.com/DACA-Project/daca/src/backend/internal/repository/anomalous_prices"
	serviceconfigrepo "github.com/DACA-Project/daca/src/backend/internal/repository/serviceconfig"
	anomalousPrices "github.com/DACA-Project/daca/src/backend/internal/service/anomalous_prices"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

func RunProcessAnomalousPricesCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	if !cfg.Cron.Jobs.ProcessAnomalousPrices.Enabled {
		logger.Error(ctx, "Cron job disabled: processing anomalous prices")
		return
	}

	logger.Info(ctx, "Cron job started: processing anomalous prices")

	anomalousRepo := anomalousrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	svc := anomalousPrices.NewService(anomalousRepo, configRepo, nil, nil, nil)

	if err := svc.ProcessAnomalousPrices(taskCtx); err != nil {
		logger.Error(ctx, "Error processing anomalous prices", logger.WithError(err))
		return
	}

	logger.Info(ctx, "Cron job completed: processing anomalous prices")
}
