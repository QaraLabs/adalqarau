package resync_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/DACA-Project/daca-api/config"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/tools/database"
)

func RunResyncContractsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	contractRepo := contract_repo.NewContractRepository(pool)
	contractService := contract.NewContractService(contractRepo)

	if !cfg.Cron.Jobs.ResyncContracts.Enabled {
		logger.Info(ctx, "Cron job disabled: resync contracts")
		return
	}

	logger.Info(ctx, "Cron job started: resync contracts")

	if err := contractService.ResyncContracts(ctx, *cfg); err != nil {
		logger.Error(ctx, "Error resync contracts", logger.WithError(err))
	}
}
