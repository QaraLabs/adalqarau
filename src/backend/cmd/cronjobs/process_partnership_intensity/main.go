package processpartnershipintensity

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	pairservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProcessPairsCron(ctx context.Context, cfg *config.Config, queries Queries) error {
	const op = "process_partnership_intensity.RunProcessPairsCron"

	if !cfg.Cron.Jobs.ProcessPairs.Enabled {
		return fmt.Errorf(
			"%s: cron job disabled: processing contracts for customer-supplier pairs",
			op,
		)
	}

	configRepo := serviceconfigsvc.NewService(queries)
	pairService := pairservice.NewCustomerSupplierPairService(
		queries,
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(
		ctx,
		"Cron job started: processing contracts for customer-supplier pairs...",
		"op",
		op,
	)
	if err := pairService.ProcessContractsForPairs(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(
		ctx,
		"Cron job completed: Processing contracts for customer-supplier pairs",
		"op",
		op,
	)

	return nil
}
