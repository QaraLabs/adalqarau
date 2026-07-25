package processacceleratedpayments

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	acceleratedpaymentsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/accelerated_payments"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	problematicservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func RunProblematicContractsCron(
	ctx context.Context,
	cfg *config.Config,
	queries Queries,
) error {
	const op = "process_accelerated_payments.RunProblematicContractsCron"

	if !cfg.Cron.Jobs.ProcessProblematicContracts.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing problematic contracts", op)
	}

	configRepo := serviceconfigsvc.NewService(serviceconfigrepo.NewRepository(queries))
	contractService := problematicservice.NewProblematicContractService(
		acceleratedpaymentsrepo.NewRepository(queries),
		nil,
		configRepo,
		nil,
		nil,
	)

	logger.Info(ctx, "Cron job started: processing problematic contracts", "op", op)

	if err := contractService.ProcessProblematicContracts(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	logger.Info(ctx, "Cron job completed: Processing problematic contracts", "op", op)

	return nil
}
