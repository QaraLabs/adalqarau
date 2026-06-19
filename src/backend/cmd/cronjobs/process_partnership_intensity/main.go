//nolint:stylecheck
package process_partnership_intensity

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	pairservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/partnership_intensity"
	serviceconfigsvc "github.com/QaraLabs/adalqarau/src/backend/internal/service/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunProcessPairsCron(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) error {
	const op = "process_partnership_intensity.RunProcessPairsCron"

	if !cfg.Cron.Jobs.ProcessPairs.Enabled {
		return fmt.Errorf(
			"%s: cron job disabled: processing contracts for customer-supplier pairs",
			op,
		)
	}

	configRepo := serviceconfigsvc.NewService(pool)
	pairService := pairservice.NewCustomerSupplierPairService(
		db.New(pool),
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
