package process_pairs

import (
	"context"

	"github.com/DACA-Project/daca-api/config"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	pair_service "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

func RunProcessPairsCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), config.DefaultCronTimeout)
	defer cancel()

	pairRepo := pair_repo.NewCustomerSupplierPairRepository(pool)
	pairService := pair_service.NewCustomerSupplierPairService(pairRepo, nil, nil)

	if !cfg.Cron.ProcessContractsForPairsEnabled {
		log.Error().Msg("Cron job disabled: processing contracts for customer-supplier pairs")
		return
	}

	log.Info().Msg("Cron job started: processing contracts for customer-supplier pairs...")

	log.Info().Msg("Processing contracts for customer-supplier pairs...")
	if err := pairService.ProcessContractsForPairs(ctx); err != nil {
		log.Error().Err(err).Msg("Error processing contracts for customer-supplier pairs")
	}

	log.Info().Msg("Cron job completed: Processing contracts for customer-supplier pairs")
}
