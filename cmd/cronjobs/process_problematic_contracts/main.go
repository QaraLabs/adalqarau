package process_problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	problematic_repo "github.com/DACA-Project/daca-api/internal/repository/problematic_contracts"
	problematic_service "github.com/DACA-Project/daca-api/internal/service/problematic_contracts"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

func RunProblematicContractsCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), config.DefaultCronTimeout)
	defer cancel()

	contractRepo := problematic_repo.NewProblematicContractRepository(pool)
	contractService := problematic_service.NewProblematicContractService(contractRepo, nil, nil)

	if !cfg.Cron.Jobs.ProcessProblematicContracts.Enabled {
		log.Error().Msg("Cron job disabled: processing problematic contracts")
		return
	}

	log.Info().Msg("Cron job started: processing problematic contracts")

	if err := contractService.ProcessProblematicContracts(ctx); err != nil {
		log.Error().Err(err).Msg("Error processing problematic contracts")
	}

	log.Info().Msg("Cron job completed: Processing problematic contracts")
}
