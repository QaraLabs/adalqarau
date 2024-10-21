package cron

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/api/handlers"
	"github.com/RomanVassilchenko/DACA/models"
	"github.com/machinebox/graphql"
)

const fetchLotsEnabled = false

func StartCron(ctx context.Context, lotService *handlers.LotService, contractService *handlers.ContractService, db *sql.DB, cfg config.API) {
	log.Println("Cron job started")

	// Fetch Lots
	if fetchLotsEnabled {
		if err := fetchLots(ctx, lotService, db, cfg); err != nil {
			log.Printf("Error fetching lots: %v", err)
		}
	}

	// Fetch Contracts
	if err := fetchContracts(ctx, contractService, db, cfg); err != nil {
		log.Printf("Error fetching contracts: %v", err)
	}
}

func fetchLots(ctx context.Context, lotService *handlers.LotService, db *sql.DB, cfg config.API) error {
	log.Println("Fetching lots data...")

	// Get last processed 'lastId' from 'cron_info' table
	lastID, err := getLastProcessedID(db, "lot")
	if err != nil {
		return err
	}

	// Initialize the URL with lastID if exists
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

		// Create the request
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %v", err)
		}

		// Add authorization header
		req.Header.Add("Authorization", "Bearer "+cfg.Token)

		// Make the request
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Errorf("failed to fetch data: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status code: %d, status: %s", resp.StatusCode, resp.Status)
		}

		// Decode the JSON response
		var data struct {
			Items    []models.Lot `json:"items"`
			NextPage string       `json:"next_page"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return fmt.Errorf("error decoding JSON response: %v", err)
		}

		// Save the fetched data to the database
		if err := lotService.FetchAndSaveLots(ctx, data.Items); err != nil {
			return fmt.Errorf("error saving lots: %v", err)
		}

		log.Printf("Successfully saved %d lots", len(data.Items))

		// Update last processed ID
		if len(data.Items) > 0 {
			lastID = data.Items[len(data.Items)-1].ID
			if err := updateLastProcessedID(db, "lot", lastID); err != nil {
				return fmt.Errorf("failed to update last processed ID: %v", err)
			}
		}

		// Check if there's a next page
		if data.NextPage == "" {
			log.Println("No more pages to fetch for lots.")
			break
		}

		// Update the URL for the next page
		url = fmt.Sprintf("%s%s", cfg.BaseURL, data.NextPage)
	}

	return nil
}

func fetchContracts(ctx context.Context, contractService *handlers.ContractService, db *sql.DB, cfg config.API) error {
	log.Println("Fetching contracts data...")

	// Get last processed 'after' value from 'cron_info' table
	after, err := getLastProcessedID(db, "contract")
	if err != nil {
		return err
	}

	// Initialize the GraphQL client
	client := graphql.NewClient(cfg.BaseURL + "/v3/graphql")

	for {
		select {
		case <-ctx.Done():
			log.Println("Cron job canceled")
			return nil
		default:
		}

		// Define the GraphQL query with variables
		query := `
        query Contract($limit: Int!, $after: Int!) {
            Contract(
                limit: $limit
                filter: { refContractTypeId: 2 }
                after: $after
            ) {
                id
                contractSum
                contractSumWnds
                faktSum
                faktSumWnds
                rootId
                parentId
            }
        }`

		// Set variables for the query
		variables := map[string]interface{}{
			"limit": 200,
			"after": after,
		}

		// Create a new request with the query and variables
		req := graphql.NewRequest(query)
		for key, value := range variables {
			req.Var(key, value)
		}

		// Set headers
		req.Header.Set("Authorization", "Bearer "+cfg.Token)
		req.Header.Set("Content-Type", "application/json")

		// Define a response structure
		var respData struct {
			Contract []models.Contract `json:"Contract"`
		}

		// Send the request
		if err := client.Run(ctx, req, &respData); err != nil {
			return fmt.Errorf("failed to fetch data: %v", err)
		}

		// Check if no data was returned
		if len(respData.Contract) == 0 {
			log.Println("No more contracts to fetch.")
			break
		}

		// Save the fetched data to the database
		if err := contractService.SaveContracts(ctx, respData.Contract); err != nil {
			return fmt.Errorf("error saving contracts: %v", err)
		}

		log.Printf("Successfully saved %d contracts", len(respData.Contract))

		// Update 'after' with the last contract ID
		after = respData.Contract[len(respData.Contract)-1].ID
		if err := updateLastProcessedID(db, "contract", after); err != nil {
			return fmt.Errorf("failed to update last processed ID: %v", err)
		}

		// If fewer contracts were returned than the limit, assume we're at the end
		if len(respData.Contract) < 200 {
			log.Println("Reached the last page of contracts.")
			break
		}
	}

	return nil
}

// Helper functions remain unchanged
func getLastProcessedID(db *sql.DB, entityType string) (int64, error) {
	var lastID int64
	query := `SELECT last_processed_id FROM cron_info WHERE entity_type = $1`
	err := db.QueryRow(query, entityType).Scan(&lastID)
	if err != nil {
		if err == sql.ErrNoRows {
			// No record exists, initialize with zero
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
