package processsuspiciouscontracts

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	suspiciouscontractsrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/suspicious_contracts"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/service/suspicious_contracts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/e2elifecycle"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5"
)

type TxSource interface {
	Begin(context.Context) (pgx.Tx, error)
}

func RunProcessSuspiciousContractsCron(
	ctx context.Context,
	cfg *config.Config,
	txSource TxSource,
	queries Queries,
	queriesForTx func(pgx.Tx) Queries,
	e2eLifecycleManager *e2elifecycle.Manager,
) error {
	const op = "process_suspicious_contracts.RunProcessSuspiciousContractsCron"

	if !cfg.Cron.Jobs.ProcessSuspiciousContracts.Enabled {
		return fmt.Errorf("%s: cron job disabled: processing suspicious contracts", op)
	}

	repo := suspiciouscontractsrepo.NewRepository(
		txSource,
		queries,
		func(tx pgx.Tx) suspiciouscontractsrepo.Queries { return queriesForTx(tx) },
	)
	svc := suspiciouscontracts.NewService(repo, cfg.SuspiciousContracts).
		WithE2ELifecycleBarrier(e2eLifecycleManager)

	logger.Info(ctx, "Cron job started: processing suspicious contracts", "op", op)
	if err := svc.RecalculateScores(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	logger.Info(ctx, "Cron job completed: processing suspicious contracts", "op", op)

	return nil
}
