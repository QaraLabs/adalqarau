package resync_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	contractrepo "github.com/DACA-Project/daca-api/internal/repository/contract"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func RunResyncContractsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	contractRepo := contractrepo.NewContractRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	contractService := contract.NewContractService(contractRepo, configRepo)

	if !cfg.Cron.Jobs.ResyncContracts.Enabled {
		logger.Info(ctx, "Cron job disabled: resync contracts")
		return
	}

	logger.Info(ctx, "Cron job started: resync contracts")

	if err := contractService.ResyncContracts(ctx, *cfg); err != nil {
		logger.Error(ctx, "Error resync contracts", logger.WithError(err))
	}
}
