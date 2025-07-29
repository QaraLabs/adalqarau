package process_minimal_dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	minimal_dumping_repo "github.com/DACA-Project/daca-api/internal/repository/minimal_dumping_contracts"
	minimal_dumping "github.com/DACA-Project/daca-api/internal/service/minimal_dumping_contracts"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

func RunProcessMinimalDumpingContractsCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), config.DefaultCronTimeout)
	defer cancel()

	minimalDumpingRepo := minimal_dumping_repo.NewRepository(pool)
	minimalDumpingSvc := minimal_dumping.NewMinimalDumpingContractsService(
		minimalDumpingRepo,
		nil,
		cfg.Cron.MinimalDumpingPercentageThreshold,
		nil,
	)

	if !cfg.Cron.Jobs.ProcessMinimalDumpingContracts.Enabled {
		log.Error().Msg("Cron job disabled: processing minimal dumping contracts")
		return
	}

	log.Info().Msg("Cron job started: processing minimal dumping contracts")

	log.Info().Msg("Processing minimal dumping contracts...")
	if err := minimalDumpingSvc.ProcessMinimalDumpingContracts(ctx); err != nil {
		log.Error().Err(err).Msg("Error processing minimal dumping contracts")
	}

	log.Info().Msg("Cron job completed: Processing minimal dumping contracts")
}
