package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/gorilla/mux"
	"github.com/machinebox/graphql"
)

type ContractRepository interface {
	InsertContracts(ctx context.Context, contracts []models.Contract) error
	FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []models.ContractSortCriteria, sortOrder []string) ([]models.ContractDiff, error)
	CalculateAndStoreContractDiffs(ctx context.Context) error
	DeleteContractDiff(ctx context.Context, id int64) error
	GetLastProcessedID(ctx context.Context, entityType string) (int64, error)
	UpdateLastProcessedID(ctx context.Context, entityType string, lastID int64) error
}

type ContractService struct {
	repo ContractRepository
}

func NewContractService(repo ContractRepository) *ContractService {
	return &ContractService{repo: repo}
}

func (s *ContractService) SaveContracts(ctx context.Context, contracts []models.Contract) error {
	const batchSize = 200
	totalContracts := len(contracts)
	log.Printf("Total contracts to process: %d", totalContracts)

	var filteredContracts []models.Contract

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

func (s *ContractService) HandleContractDiffRequest(w http.ResponseWriter, r *http.Request) {

	pageStr := r.URL.Query().Get("page")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		http.Error(w, "Invalid page number", http.StatusBadRequest)
		return
	}

	limit := 20
	offset := (page - 1) * limit

	sortCriteria := r.URL.Query()["sort"]
	sortOrder := r.URL.Query()["order"]

	var criteria []models.ContractSortCriteria
	for _, sortField := range sortCriteria {
		switch strings.ToLower(sortField) {
		case "contract_sum_diff_percent":
			criteria = append(criteria, models.ContractSumDiffPercent)
		case "contract_sum_wnds_diff_percent":
			criteria = append(criteria, models.ContractSumWndsDiffPercent)
		case "fakt_sum_diff_percent":
			criteria = append(criteria, models.FaktSumDiffPercent)
		case "fakt_sum_wnds_diff_percent":
			criteria = append(criteria, models.FaktSumWndsDiffPercent)
		default:
			http.Error(w, fmt.Sprintf("Invalid sort parameter: %s", sortField), http.StatusBadRequest)
			return
		}
	}

	contractDiffs, err := s.repo.FetchStoredContractDiffs(context.Background(), limit, offset, criteria, sortOrder)
	if err != nil {
		http.Error(w, "Failed to fetch contract diffs", http.StatusInternalServerError)
		return
	}

	if len(contractDiffs) == 0 {
		http.Error(w, "No contracts found", http.StatusNotFound)
		return
	}

	for i := range contractDiffs {
		contractDiffs[i].LastContractURL = fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", contractDiffs[i].LastID)
		contractDiffs[i].FirstContractURL = fmt.Sprintf("https://goszakup.gov.kz/ru/egzcontract/cpublic/show/%d", contractDiffs[i].FirstID)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(contractDiffs); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func (s *ContractService) CalculateAndStoreContractDiffs(ctx context.Context) error {
	return s.repo.CalculateAndStoreContractDiffs(ctx)
}

func (s *ContractService) HandleDeleteContract(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := s.repo.DeleteContractDiff(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete contract diff", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *ContractService) FetchContracts(ctx context.Context, cfg config.API) error {
	log.Println("Fetching contracts data...")

	after, err := s.repo.GetLastProcessedID(ctx, "contract")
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

		if err := s.SaveContracts(ctx, respData.Contract); err != nil {
			return fmt.Errorf("error saving contracts: %v", err)
		}

		log.Printf("Successfully saved %d contracts", len(respData.Contract))

		after = respData.Contract[len(respData.Contract)-1].ID
		if err := s.repo.UpdateLastProcessedID(ctx, "contract", after); err != nil {
			return fmt.Errorf("failed to update last processed ID: %v", err)
		}

		if len(respData.Contract) < 200 {
			log.Println("Reached the last page of contracts.")
			break
		}
	}

	return nil
}
