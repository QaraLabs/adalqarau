package process_accelerated_payments

import (
	"context"
	"errors"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	problematicrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/accelerated_payments"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
	problematicservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/accelerated_payments"
)

func RunProblematicContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	if !cfg.Cron.Jobs.ProcessProblematicContracts.Enabled {
		return errors.New("cron job disabled: processing problematic contracts")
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

	logger.Info(ctx, "Cron job started: processing problematic contracts")

	if err := contractService.ProcessProblematicContracts(ctx); err != nil {
		return err
	}

	logger.Info(ctx, "Cron job completed: Processing problematic contracts")

	return nil
}
