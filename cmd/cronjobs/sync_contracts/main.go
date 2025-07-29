package sync_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

func RunSyncContractsCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx := context.Background()

	contractRepo := contract_repo.NewContractRepository(pool)
	contractService := contract.NewContractService(contractRepo)

	if !cfg.Cron.Jobs.SyncContracts.Enabled {
		log.Info().Msg("Cron job disabled: fetching contracts")
		return
	}

	log.Info().Msg("Cron job started: fetching contracts")

	if err := contractService.FetchContracts(ctx, *cfg); err != nil {
		log.Error().Err(err).Msg("Error fetching contracts")
	}
}
