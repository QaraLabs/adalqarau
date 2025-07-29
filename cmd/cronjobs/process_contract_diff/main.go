package process_contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

func RunContractDiffCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), config.DefaultCronTimeout)
	defer cancel()

	contractDiffRepo := contract_diff_repo.NewContractDiffRepository(pool)
	contractDiffService := contract_diff.NewContractDiffService(contractDiffRepo, nil, nil)

	if !cfg.Cron.Jobs.ProcessContractDiff.Enabled {
		log.Error().Msg("Cron job disabled: processing contracts diff")
		return
	}

	log.Info().Msg("Cron job started: processing contracts diff")

	log.Info().Msg("Processing contracts diff...")
	if err := contractDiffService.ProcessContractDiffs(ctx, *cfg); err != nil {
		log.Error().Err(err).Msg("Error processing contracts diff")
	}

	log.Info().Msg("Cron job completed: Processing contracts diff")
}
