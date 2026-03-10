package process_suspicious_contracts

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca/src/backend/config"
	suspiciouscontractsrepo "github.com/DACA-Project/daca/src/backend/internal/repository/suspicious_contracts"
	suspiciouscontracts "github.com/DACA-Project/daca/src/backend/internal/service/suspicious_contracts"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

func RunProcessSuspiciousContractsCron(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) {
	if err := RunProcessSuspiciousContractsCronE(ctx, cfg, pool); err != nil {
		logger.Error(ctx, "Error processing suspicious contracts", logger.WithError(err))
	}
}

func RunProcessSuspiciousContractsCronE(
	ctx context.Context,
	cfg *config.Config,
	pool database.DBPool,
) error {
	if !cfg.Cron.Jobs.ProcessSuspiciousContracts.Enabled {
		return errors.New("cron job disabled: processing suspicious contracts")
	}

	taskCtx, cancel := context.WithTimeout(ctx, config.MaxCronJobTimeout)
	defer cancel()

	repo := suspiciouscontractsrepo.NewRepository(pool)
	svc := suspiciouscontracts.NewService(repo, cfg.SuspiciousContracts)

	logger.Info(ctx, "Cron job started: processing suspicious contracts")
	if err := svc.RecalculateScores(taskCtx); err != nil {
		return err
	}
	logger.Info(ctx, "Cron job completed: processing suspicious contracts")

	return nil
}
