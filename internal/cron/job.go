package cron

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/api/handlers"
	"github.com/RomanVassilchenko/DACA/models"
	"github.com/machinebox/graphql"
)

func StartProcessPairsCron(ctx context.Context, pairService *handlers.CustomerSupplierPairService, db *sql.DB, cfg config.Config) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	log.Println("Cron job started: processing contracts for customer-supplier pairs...")

	if !cfg.Cron.ProcessContractsForPairsEnabled {
		log.Println("Cron job disabled: processing contracts for customer-supplier pairs")
		return
	}

	if err := processPairs(ctx, pairService, db, cfg.API); err != nil {
		log.Printf("Error processing contracts for customer-supplier pairs: %v", err)
	}
}

func ProcessContractsDiffCron(ctx context.Context, contractService *handlers.ContractService, db *sql.DB, cfg config.Config) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	log.Println("Cron job started: processing contracts diff")

	if !cfg.Cron.ProcessContractsDiffEnabled {
		log.Println("Cron job disabled: processing contracts diff")
		return
	}

	if err := processContractsDiff(ctx, contractService, db, cfg.API); err != nil {
		log.Printf("Error processing contracts diff: %v", err)
	}
}

func StartSyncContractsCron(ctx context.Context, contractService *handlers.ContractService, db *sql.DB, cfg config.Config) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	log.Println("Cron job started: fetching contracts")

	if !cfg.Cron.FetchContractsEnabled {
		log.Println("Cron job disabled: fetching contracts")
		return
	}

	if err := fetchContracts(ctx, contractService, db, cfg.API); err != nil {
		log.Printf("Error fetching contracts: %v", err)
	}
}

func fetchContracts(ctx context.Context, contractService *handlers.ContractService, db *sql.DB, cfg config.API) error {
	log.Println("Fetching contracts data...")

	after, err := getLastProcessedID(db, "contract")
	if err != nil {
		return err
	}

	client := graphql.NewClient(cfg.BaseURL + "/v3/graphql")

	for {
		select {
		case <-ctx.Done():
			log.Println("Cron job canceled")
			return nil
		default:
		}

		query := `
        query Contract($limit: Int!, $after: Int!) {
            Contract(
                limit: $limit
                after: $after
            ) {
                id
                contractSum
                contractSumWnds
                faktSum
                faktSumWnds
                rootId
                parentId
								refContractYearTypeId

                customerBin
                supplierBiin
                crdate
                lastUpdateDate
                finYear
            }
        }`

		variables := map[string]interface{}{
			"limit": 200,
			"after": after,
		}

		req := graphql.NewRequest(query)
		for key, value := range variables {
			req.Var(key, value)
		}

		req.Header.Set("Authorization", "Bearer "+cfg.Token)
		req.Header.Set("Content-Type", "application/json")

		var respData struct {
			Contract []models.Contract `json:"Contract"`
		}

		if err := client.Run(ctx, req, &respData); err != nil {
			return fmt.Errorf("failed to fetch data: %v", err)
		}

		if len(respData.Contract) == 0 {
			log.Println("No more contracts to fetch.")
			break
		}

		if err := contractService.SaveContracts(ctx, respData.Contract); err != nil {
			return fmt.Errorf("error saving contracts: %v", err)
		}

		log.Printf("Successfully saved %d contracts", len(respData.Contract))

		after = respData.Contract[len(respData.Contract)-1].ID
		if err := updateLastProcessedID(db, "contract", after); err != nil {
			return fmt.Errorf("failed to update last processed ID: %v", err)
		}

		if len(respData.Contract) < 200 {
			log.Println("Reached the last page of contracts.")
			break
		}
	}

	return nil
}

func getLastProcessedID(db *sql.DB, entityType string) (int64, error) {
	var lastID int64
	query := `SELECT last_processed_id FROM cron_info WHERE entity_type = $1`
	err := db.QueryRow(query, entityType).Scan(&lastID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return lastID, nil
}

func updateLastProcessedID(db *sql.DB, entityType string, lastID int64) error {
	query := `
        INSERT INTO cron_info (entity_type, last_processed_id)
        VALUES ($1, $2)
        ON CONFLICT (entity_type) DO UPDATE
        SET last_processed_id = $2
    `
	_, err := db.Exec(query, entityType, lastID)
	return err
}

func processPairs(ctx context.Context, pairService *handlers.CustomerSupplierPairService, db *sql.DB, cfg config.API) error {
	log.Println("Processing contracts for customer-supplier pairs...")
	if err := pairService.ProcessContractsForPairs(ctx); err != nil {
		return fmt.Errorf("error processing contracts for customer-supplier pairs: %v", err)
	}
	return nil
}

func processContractsDiff(ctx context.Context, contractService *handlers.ContractService, db *sql.DB, cfg config.API) error {
	log.Println("Processing contracts diff...")
	if err := contractService.CalculateAndStoreContractDiffs(ctx); err != nil {
		return fmt.Errorf("error processing contracts diff: %v", err)
	}
	return nil
}
