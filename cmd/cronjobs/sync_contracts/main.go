package sync_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	contractrepo "github.com/DACA-Project/daca-api/internal/repository/contract"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func RunSyncContractsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	contractRepo := contractrepo.NewContractRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	contractService := contract.NewContractService(contractRepo, configRepo)

	if !cfg.Cron.Jobs.SyncContracts.Enabled {
		logger.Info(ctx, "Cron job disabled: fetching contracts")
		return
	}

	logger.Info(ctx, "Cron job started: fetching contracts")

	businessCfg, _ := configRepo.GetBusinessConfig(ctx)
	if businessCfg.ParallelWorkersEnabled {
		logger.Info(ctx, "Parallel workers enabled, starting parallel sync")
		if err := contractService.FetchContractsParallel(ctx, *cfg); err != nil {
			logger.Error(ctx, "Error in parallel fetch", logger.WithError(err))
		}
	} else {
		if err := contractService.FetchContracts(ctx, *cfg); err != nil {
			logger.Error(ctx, "Error fetching contracts", logger.WithError(err))
		}
	}
}
