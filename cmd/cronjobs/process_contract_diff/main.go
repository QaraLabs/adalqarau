package process_contract_diff

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/config"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	"github.com/jackc/pgx/v5/pgxpool"
	log "github.com/sirupsen/logrus"
)

func RunContractDiffCron(cfg *config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	contractDiffRepo := contract_diff_repo.NewContractDiffRepository(pool)
	contractDiffService := contract_diff.NewContractDiffService(contractDiffRepo, nil)

	if !cfg.Cron.ProcessContractsDiffEnabled {
		log.Errorf("Cron job disabled: processing contracts diff")
		return
	}

	log.Println("Cron job started: processing contracts diff")

	log.Println("Processing contracts diff...")
	if err := contractDiffService.ProcessContractDiffs(ctx, *cfg); err != nil {
		log.Errorf("Error processing contracts diff: %v", err)
	}

	log.Println("Cron job completed: Processing contracts diff")
}
