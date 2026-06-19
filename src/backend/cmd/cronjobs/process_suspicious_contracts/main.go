//nolint:stylecheck
package process_suspicious_contracts

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	suspiciouscontractsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/suspicious_contracts"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RunProcessSuspiciousContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool *pgxpool.Pool,
) error {
	const op = "process_suspicious_contracts.RunProcessSuspiciousContractsCron"

	if !cfg.Cron.Jobs.ProcessSuspiciousContracts.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing suspicious contracts", op)
	}

	repo := suspiciouscontractsrepo.NewRepository(pool)
	svc := suspiciouscontracts.NewService(repo, cfg.SuspiciousContracts)

	logger.Info(ctx, "Cron job started: processing suspicious contracts", "op", op)
	if err := svc.RecalculateScores(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	logger.Info(ctx, "Cron job completed: processing suspicious contracts", "op", op)

	return nil
}
