package process_partnership_intensity

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	pairrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/partnership_intensity"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	pairservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/database"
)

func RunProcessPairsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	if err := RunProcessPairsCronE(ctx, cfg, pool); err != nil {
		logger.Error(
			ctx,
			"Error processing contracts for customer-supplier pairs",
			logger.WithError(err),
		)
	}
}

func RunProcessPairsCronE(ctx context.Context, cfg *config.Config, pool database.DBPool) error {
	if !cfg.Cron.Jobs.ProcessPairs.Enabled {
		return errors.New("cron job disabled: processing contracts for customer-supplier pairs")
	}

	pairRepo := pairrepo.NewCustomerSupplierPairRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	pairService := pairservice.NewCustomerSupplierPairService(pairRepo, nil, configRepo, nil, nil)

	logger.Info(ctx, "Cron job started: processing contracts for customer-supplier pairs...")
	if err := pairService.ProcessContractsForPairs(ctx); err != nil {
		return err
	}

	logger.Info(ctx, "Cron job completed: Processing contracts for customer-supplier pairs")

	return nil
}
