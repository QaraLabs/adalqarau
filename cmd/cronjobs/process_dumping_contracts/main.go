package process_dumping_contracts

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"

	"github.com/DACA-Project/daca-api/config"
	dumping_repo "github.com/DACA-Project/daca-api/internal/repository/dumping_contracts"
	dumping "github.com/DACA-Project/daca-api/internal/service/dumping_contracts"
)

func RunProcessDumpingContractsCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), config.DefaultCronTimeout)
	defer cancel()

	dumpingRepo := dumping_repo.NewDumpingContractsRepository(pool)
	dumpingSvc := dumping.NewDumpingContractsService(
		dumpingRepo,
		nil,
		cfg.Cron.DumpingPercentageThreshold,
		nil,
	)

	if !cfg.Cron.Jobs.ProcessDumpingContracts.Enabled {
		log.Error().Msg("Cron job disabled: processing dumping contracts")
		return
	}

	log.Info().Msg("Cron job started: processing dumping contracts")

	log.Info().Msg("Processing dumping contracts...")
	if err := dumpingSvc.ProcessDumpingContracts(ctx); err != nil {
		log.Error().Err(err).Msg("Error processing dumping contracts")
	}

	log.Info().Msg("Cron job completed: Processing dumping contracts")
}
