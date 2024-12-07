package process_contract_diff

import (
	"context"
	"database/sql"
	"time"

	"github.com/DACA-Project/daca-api/config"
	contract_repo "github.com/DACA-Project/daca-api/internal/repository/contract"
	"github.com/DACA-Project/daca-api/internal/service/contract"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func RunContractDiffCron(cfg *config.Config, dbConn *sql.DB) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	contractRepo := contract_repo.NewContractRepository(dbConn)
	contractService := contract.NewContractService(contractRepo, nil)

	if !cfg.Cron.ProcessContractsDiffEnabled {
		log.Println("Cron job disabled: processing contracts diff")
		return
	}

	log.Println("Cron job started: processing contracts diff")

	log.Println("Processing contracts diff...")
	if err := contractService.CalculateAndStoreContractDiffs(ctx, *cfg); err != nil {
		log.Printf("Error processing contracts diff: %v", err)
	}

	log.Println("Cron job completed: Processing contracts diff")
}
