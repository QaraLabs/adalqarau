package gap_fill_contracts_5

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	contractrepo "github.com/DACA-Project/daca-api/internal/repository/contract"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/DACA-Project/daca-api/internal/tools/database"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

const (
	entityType = "contract_gap_fill_5"
	startID    = 10400000
	endID      = 15000000
)

func RunGapFillContractsCron(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	contractRepo := contractrepo.NewContractRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	contractService := contract.NewContractService(contractRepo, configRepo)

	if !cfg.Cron.Jobs.GapFillContracts5.Enabled {
		logger.Info(ctx, "Cron job disabled: gap fill contracts 5")
		return
	}

	logger.Info(ctx, "Cron job started: gap fill contracts 5",
		logger.WithInt64("start_id", startID),
		logger.WithInt64("end_id", endID))

	if err := contractService.GapFillContracts(ctx, *cfg, entityType, startID, endID); err != nil {
		logger.Error(ctx, "Error in gap fill contracts 5", logger.WithError(err))
	}
}
