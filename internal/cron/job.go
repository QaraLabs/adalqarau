// internal/cron/job.go
package cron

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/api/handlers"
	"github.com/RomanVassilchenko/DACA/models"
)

func StartCron(ctx context.Context, lotService *handlers.LotService, cfg config.API) {
	log.Println("Cron job started: fetching lots data")

	// Initialize the URL for the first page
	url := fmt.Sprintf("%s/v3/lots?limit=100", cfg.BaseURL)

	for {
		// Check if the context has been canceled
		select {
		case <-ctx.Done():
			log.Println("Cron job canceled")
			return
		default:
			// Continue to fetch data if context is still active
		}

		// Create a new request for each page
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			log.Printf("Failed to create request: %v", err)
			return
		}

		// Add authorization header
		req.Header.Add("Authorization", "Bearer "+cfg.Token)

		// Make the request
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Printf("Failed to fetch data: %v", err)
			return
		}
		defer resp.Body.Close()

		// Check for a successful response
		if resp.StatusCode != http.StatusOK {
			log.Printf("Unexpected status code: %d, status: %s", resp.StatusCode, resp.Status)
			return
		}

		// Decode the JSON response
		var data struct {
			Items    []models.Lot `json:"items"`
			NextPage string       `json:"next_page"`
		}

		log.Printf("Fetched data: %s", resp.Body)

		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			log.Printf("Error decoding JSON response: %v", err)
			return
		}

		// Save the fetched data to the database
		if err := lotService.FetchAndSaveLots(ctx, data.Items); err != nil {
			log.Printf("Error saving lots: %v", err)
			return
		} else {
			log.Printf("Successfully saved %d lots", len(data.Items))
		}

		// If there's no next page, we're done
		if data.NextPage == "" {
			log.Println("No more pages to fetch.")
			return
		}

		// Update the URL for the next page
		url = fmt.Sprintf("%s%s", cfg.BaseURL, data.NextPage)
	}
}
