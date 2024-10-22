package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/RomanVassilchenko/DACA/models"
	"github.com/RomanVassilchenko/DACA/pkg/db"
	"github.com/gorilla/mux"
)

type ContractService struct {
	repo *db.ContractRepository
}

func NewContractService(repo *db.ContractRepository) *ContractService {
	return &ContractService{repo: repo}
}

// SaveContracts filters and saves contracts to the database in batches of 200.
func (s *ContractService) SaveContracts(ctx context.Context, contracts []models.Contract) error {
	const batchSize = 200
	totalContracts := len(contracts)
	log.Printf("Total contracts to process: %d", totalContracts)

	var filteredContracts []models.Contract

	// Filter contracts where any of the required fields is >= 10,000,000
	for _, contract := range contracts {
		if (contract.ContractSum >= 10000000 ||
			contract.ContractSumWnds >= 10000000 ||
			contract.FaktSum >= 10000000 ||
			contract.FaktSumWnds >= 10000000) && contract.RefContractYearTypeID == 1 {
			filteredContracts = append(filteredContracts, contract)
		}
	}

	totalFilteredContracts := len(filteredContracts)
	log.Printf("Filtered contracts to save: %d", totalFilteredContracts)

	// Process filtered contracts in batches
	for start := 0; start < totalFilteredContracts; start += batchSize {
		end := start + batchSize
		if end > totalFilteredContracts {
			end = totalFilteredContracts
		}

		batch := filteredContracts[start:end]

		if err := s.repo.InsertContracts(ctx, batch); err != nil {
			return err
		}

		log.Printf("Saved batch of %d contracts (%d/%d)", len(batch), end, totalFilteredContracts)
	}

	return nil
}

// HandleContractRequest processes the request and returns contract details with multipliers
func (s *ContractService) HandleContractRequest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pageStr := vars["page"]

	// Parse the page number from the request
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		http.Error(w, "Invalid page number", http.StatusBadRequest)
		return
	}

	// Calculate offset for pagination
	limit := 20
	offset := (page - 1) * limit

	// Call the repository to get the contract diffs
	contractDiffs, err := s.repo.FetchContractsWithDiffs(context.Background(), limit, offset)
	if err != nil {
		http.Error(w, "Failed to fetch contract diffs", http.StatusInternalServerError)
		return
	}

	// If no results were found
	if len(contractDiffs) == 0 {
		http.Error(w, "No contracts found", http.StatusNotFound)
		return
	}

	// Format the contract URLs and send the response
	for i := range contractDiffs {
		contractDiffs[i].LastContractURL = fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", contractDiffs[i].LastID)
		contractDiffs[i].FirstContractURL = fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", contractDiffs[i].FirstID)
	}

	// Send the response as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(contractDiffs)
}
