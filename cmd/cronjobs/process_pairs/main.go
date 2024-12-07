package process_pairs

import (
	"context"
	"database/sql"
	"time"

	"github.com/DACA-Project/daca-api/config"
	pair_repo "github.com/DACA-Project/daca-api/internal/repository/customer_supplier_pair"
	pair_service "github.com/DACA-Project/daca-api/internal/service/customer_supplier_pair"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func RunProcessPairsCron(cfg *config.Config, dbConn *sql.DB) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	pairRepo := pair_repo.NewCustomerSupplierPairRepository(dbConn)
	pairService := pair_service.NewCustomerSupplierPairService(pairRepo, nil)

	if !cfg.Cron.ProcessContractsForPairsEnabled {
		log.Println("Cron job disabled: processing contracts for customer-supplier pairs")
		return
	}

	log.Println("Cron job started: processing contracts for customer-supplier pairs...")

	log.Println("Processing contracts for customer-supplier pairs...")
	if err := pairService.ProcessContractsForPairs(ctx); err != nil {
		log.Printf("Error processing contracts for customer-supplier pairs: %v", err)
	}

	log.Println("Cron job completed: Processing contracts for customer-supplier pairs")
}
