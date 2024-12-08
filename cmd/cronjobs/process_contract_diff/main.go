package process_contract_diff

import (
	"context"
	"database/sql"
	"time"

	"github.com/DACA-Project/daca-api/config"
	contract_diff_repo "github.com/DACA-Project/daca-api/internal/repository/contract_diff"
	"github.com/DACA-Project/daca-api/internal/service/contract_diff"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func RunContractDiffCron(cfg *config.Config, dbConn *sql.DB) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	contractDiffRepo := contract_diff_repo.NewContractDiffRepository(dbConn)
	contractDiffService := contract_diff.NewContractDiffService(contractDiffRepo, nil)

	if !cfg.Cron.ProcessContractsDiffEnabled {
		log.Println("Cron job disabled: processing contracts diff")
		return
	}

	log.Println("Cron job started: processing contracts diff")

	log.Println("Processing contracts diff...")
	if err := contractDiffService.ProcessContractDiffs(ctx, *cfg); err != nil {
		log.Printf("Error processing contracts diff: %v", err)
	}

	log.Println("Cron job completed: Processing contracts diff")
}
