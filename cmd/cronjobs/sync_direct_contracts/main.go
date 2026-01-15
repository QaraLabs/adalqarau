package sync_direct_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	directrepo "github.com/DACA-Project/daca-api/internal/repository/direct_contracts"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	directservice "github.com/DACA-Project/daca-api/internal/service/direct_contracts"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func RunSyncDirectContractsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	directRepo := directrepo.NewDirectContractsRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	directService := directservice.NewDirectContractsService(directRepo, configRepo)

	if !cfg.Cron.Jobs.SyncDirectContracts.Enabled {
		logger.Info(ctx, "Cron job disabled: fetching direct contracts")
		return
	}

	logger.Info(ctx, "Cron job started: fetching direct contracts")

	if err := directService.FetchDirectContracts(ctx, *cfg); err != nil {
		logger.Error(ctx, "Error fetching direct contracts", logger.WithError(err))
	}
}
