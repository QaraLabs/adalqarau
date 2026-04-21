package process_anomalous_prices

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	anomalousrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	anomalousPrices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessAnomalousPricesCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	if err := RunProcessAnomalousPricesCronE(ctx, cfg, pool); err != nil {
		logger.Error(ctx, "Error processing anomalous prices", logger.WithError(err))
	}
}

func RunProcessAnomalousPricesCronE(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) error {
	if !cfg.Cron.Jobs.ProcessAnomalousPrices.Enabled {
		return errors.New("cron job disabled: processing anomalous prices")
	}

	logger.Info(ctx, "Cron job started: processing anomalous prices")

	anomalousRepo := anomalousrepo.NewRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	svc := anomalousPrices.NewService(anomalousRepo, configRepo, nil, nil, nil)

	if err := svc.ProcessAnomalousPrices(ctx); err != nil {
		return err
	}

	logger.Info(ctx, "Cron job completed: processing anomalous prices")

	return nil
}
