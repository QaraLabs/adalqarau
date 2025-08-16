package sync_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/config"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

func RunSyncContractsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	contractRepo := contract_repo.NewContractRepository(pool)
	contractService := contract.NewContractService(contractRepo)

	if !cfg.Cron.Jobs.SyncContracts.Enabled {
		logger.Info(ctx, "Cron job disabled: fetching contracts")
		return
	}

	logger.Info(ctx, "Cron job started: fetching contracts")

	if err := contractService.FetchContracts(ctx, *cfg); err != nil {
		logger.Error(ctx, "Error fetching contracts", logger.WithError(err))
	}
}
