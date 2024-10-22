package cron

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/api/handlers"
	"github.com/RomanVassilchenko/DACA/models"
	"github.com/machinebox/graphql"
)

const (
	fetchLotsEnabled                = true
	fetchContractsEnabled           = true
	fetchSubjectsEnabled            = true
	processContractsForPairsEnabled = true
)

func StartCron(ctx context.Context, lotService *handlers.LotService, contractService *handlers.ContractService, subjectService *handlers.SubjectService, pairService *handlers.CustomerSupplierPairService, db *sql.DB, cfg config.API) {
	log.Println("Cron job started")

	var wg sync.WaitGroup

	if fetchLotsEnabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fetchLots(ctx, lotService, db, cfg); err != nil {
				log.Printf("Error fetching lots: %v", err)
			}
		}()
	}

	if fetchContractsEnabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fetchContracts(ctx, contractService, db, cfg); err != nil {
				log.Printf("Error fetching contracts: %v", err)
			}
		}()
	}

	if fetchSubjectsEnabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fetchSubjects(ctx, subjectService, db, cfg); err != nil {
				log.Printf("Error fetching subjects: %v", err)
			}
		}()
	}

	if processContractsForPairsEnabled {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := processContractsForPairs(ctx, pairService, db, cfg); err != nil {
				log.Printf("Error processing contracts for customer-supplier pairs: %v", err)
			}
		}()
	}

	wg.Wait()

	log.Println("Cron job completed")
}

func fetchLots(ctx context.Context, lotService *handlers.LotService, db *sql.DB, cfg config.API) error {
	log.Println("Fetching lots data...")

	lastID, err := getLastProcessedID(db, "lot")
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/v3/lots?limit=100", cfg.BaseURL)
	if lastID > 0 {
		url = fmt.Sprintf("%s/v3/lots?limit=100&lastId=%d", cfg.BaseURL, lastID)
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("Cron job canceled")
			return nil
		default:
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %v", err)
		}

		req.Header.Add("Authorization", "Bearer "+cfg.Token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Errorf("failed to fetch data: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code: %d, status: %s", resp.StatusCode, resp.Status)
		}

		var data struct {
			Items    []models.Lot `json:"items"`
			NextPage string       `json:"next_page"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return fmt.Errorf("error decoding JSON response: %v", err)
		}

		if err := lotService.FetchAndSaveLots(ctx, data.Items); err != nil {
			return fmt.Errorf("error saving lots: %v", err)
		}

		log.Printf("Successfully saved %d lots", len(data.Items))

		if len(data.Items) > 0 {
			lastID = data.Items[len(data.Items)-1].ID
			if err := updateLastProcessedID(db, "lot", lastID); err != nil {
				return fmt.Errorf("failed to update last processed ID: %v", err)
			}
		}

		if data.NextPage == "" {
			log.Println("No more pages to fetch for lots.")
			break
		}

		url = fmt.Sprintf("%s%s", cfg.BaseURL, data.NextPage)
	}

	return nil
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

func fetchSubjects(ctx context.Context, subjectService *handlers.SubjectService, db *sql.DB, cfg config.API) error {
	log.Println("Fetching subjects data...")

	after, err := getLastProcessedID(db, "subject")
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
            query Subjects($limit: Int!, $after: Int!) {
                Subjects(
                    limit: $limit
                    after: $after
                ) {
                    bin
                    iin
                    nameRu
                }
            }
        `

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
			Subjects []models.Subject `json:"Subjects"`
		}

		if err := client.Run(ctx, req, &respData); err != nil {
			return fmt.Errorf("failed to fetch data: %v", err)
		}

		if len(respData.Subjects) == 0 {
			log.Println("No more subjects to fetch.")
			break
		}

		if err := subjectService.SaveSubjects(ctx, respData.Subjects); err != nil {
			return fmt.Errorf("error saving subjects: %v", err)
		}

		log.Printf("Successfully saved %d subjects", len(respData.Subjects))

		after += int64(len(respData.Subjects))
		if err := updateLastProcessedID(db, "subject", after); err != nil {
			return fmt.Errorf("failed to update last processed ID: %v", err)
		}

		if len(respData.Subjects) < 100 {
			log.Println("Reached the last page of subjects.")
			break
		}

		time.Sleep(1 * time.Second)
	}

	return nil
}

func processContractsForPairs(ctx context.Context, pairService *handlers.CustomerSupplierPairService, db *sql.DB, cfg config.API) error {
	log.Println("Processing contracts for customer-supplier pairs...")

	after, err := getLastProcessedID(db, "contract_pairs")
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
                    filter: { refContractTypeId: 1 }
                ) {
                    id
                    customerBin
                    supplierBiin
                }
            }
        `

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
			Contract []struct {
				ID          int64  `json:"id"`
				CustomerBIN string `json:"customerBin"`
				SupplierBIN string `json:"supplierBiin"`
			} `json:"Contract"`
		}

		if err := client.Run(ctx, req, &respData); err != nil {
			return fmt.Errorf("failed to fetch data: %v", err)
		}

		if len(respData.Contract) == 0 {
			log.Println("No more contracts to fetch.")
			break
		}

		pairCounts := make(map[string]*models.CustomerSupplierPair)

		for _, contract := range respData.Contract {
			if contract.CustomerBIN != "" && contract.SupplierBIN != "" {
				key := contract.CustomerBIN + "_" + contract.SupplierBIN
				if pairCounts[key] == nil {
					pairCounts[key] = &models.CustomerSupplierPair{
						CustomerBIN: contract.CustomerBIN,
						SupplierBIN: contract.SupplierBIN,
						Count:       1,
					}
				} else {
					pairCounts[key].Count++
				}
			}
		}

		// Convert map to slice
		pairs := make([]models.CustomerSupplierPair, 0, len(pairCounts))
		for _, pair := range pairCounts {
			pairs = append(pairs, *pair)
		}

		if err := pairService.UpdatePairCounts(ctx, pairs); err != nil {
			return fmt.Errorf("error updating customer-supplier pairs: %v", err)
		}

		log.Printf("Successfully processed %d contracts", len(respData.Contract))

		after += int64(len(respData.Contract))
		if err := updateLastProcessedID(db, "contract_pairs", after); err != nil {
			return fmt.Errorf("failed to update last processed ID: %v", err)
		}

		if len(respData.Contract) < 200 {
			log.Println("Reached the last page of contracts.")
			break
		}

		time.Sleep(1 * time.Second)
	}

	return nil
}
