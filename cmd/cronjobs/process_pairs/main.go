package main

import (
	"context"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/RomanVassilchenko/DACA/cmd/cronjobs"
	"github.com/RomanVassilchenko/DACA/internal/repository"
	"github.com/RomanVassilchenko/DACA/internal/service"
	_ "github.com/lib/pq"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	cfg, dbConn, err := cronjobs.Init(ctx)
	if err != nil {
		log.WithError(err).Fatal("Failed to initialize")
	}

	pairRepo := repository.NewCustomerSupplierPairRepository(dbConn)
	pairService := service.NewCustomerSupplierPairService(pairRepo)

	if !cfg.Cron.ProcessContractsForPairsEnabled {
		log.Println("Cron job disabled: processing contracts for customer-supplier pairs")
		return
	}

	log.Println("Cron job started: processing contracts for customer-supplier pairs...")

	log.Println("Processing contracts for customer-supplier pairs...")
	if err := pairService.ProcessContractsForPairs(ctx); err != nil {
		log.Printf("Error processing contracts for customer-supplier pairs: %v", err)
	}

	log.Println("Cron job completed")
}
