package process_accelerated_payments

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	problematicrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/accelerated_payments"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	problematicservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunProblematicContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_accelerated_payments.RunProblematicContractsCron"

	if !cfg.Cron.Jobs.ProcessProblematicContracts.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing problematic contracts", op)
	}

	contractRepo := problematicrepo.NewProblematicContractRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	contractService := problematicservice.NewProblematicContractService(
		contractRepo,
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
