package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/RomanVassilchenko/DACA/config"
	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/gorilla/mux"
	"github.com/machinebox/graphql"
)

type ContractRepository interface {
	InsertContracts(ctx context.Context, contracts []models.Contract) error
	FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []models.ContractSortCriteria, sortOrder []string) ([]models.ContractDiff, error)
	CalculateAndStoreContractDiffs(ctx context.Context, threshold float64) error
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

func (s *ContractService) SaveContracts(ctx context.Context, cfg config.Config, contracts []models.Contract) error {
	batchSize := cfg.Cron.SaveContractsBatchSize
	threshold := cfg.Cron.ContractSumThreshold
	totalContracts := len(contracts)
	log.Printf("Total contracts to process: %d", totalContracts)

	var filteredContracts []models.Contract

	for _, contract := range contracts {
		if (contract.ContractSum >= threshold ||
			contract.ContractSumWnds >= threshold ||
			contract.FaktSum >= threshold ||
			contract.FaktSumWnds >= threshold) && contract.RefContractYearTypeID == 1 {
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
			return fmt.Errorf("failed to insert contracts batch: %w", err)
		}

		log.WithFields(log.Fields{
			"batch_size": len(batch),
			"progress":   fmt.Sprintf("%d/%d", end, totalFilteredContracts),
		}).Info("Saved batch of contracts")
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
	validSortFields := map[string]models.ContractSortCriteria{
		"contract_sum_diff_percent":      models.ContractSumDiffPercent,
		"contract_sum_wnds_diff_percent": models.ContractSumWndsDiffPercent,
		"fakt_sum_diff_percent":          models.FaktSumDiffPercent,
		"fakt_sum_wnds_diff_percent":     models.FaktSumWndsDiffPercent,
	}

	for _, sortField := range sortCriteria {
		if criterion, ok := validSortFields[strings.ToLower(sortField)]; ok {
			criteria = append(criteria, criterion)
		} else {
			http.Error(w, fmt.Sprintf("Invalid sort parameter: %s", sortField), http.StatusBadRequest)
			return
		}
	}

	ctx := r.Context()
	contractDiffs, err := s.repo.FetchStoredContractDiffs(ctx, limit, offset, criteria, sortOrder)
	if err != nil {
		log.WithError(err).Error("Failed to fetch contract diffs")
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
		log.WithError(err).Error("Failed to encode response")
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func (s *ContractService) CalculateAndStoreContractDiffs(ctx context.Context, cfg config.Config) error {
	threshold := cfg.Cron.ContractDiffPercentageThreshold
	return s.repo.CalculateAndStoreContractDiffs(ctx, threshold)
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

func (s *ContractService) FetchContracts(ctx context.Context, cfg config.Config) error {
	log.Println("Fetching contracts data...")

	after, err := s.repo.GetLastProcessedID(ctx, "contract")
	if err != nil {
		return err
	}

	client := graphql.NewClient(cfg.API.BaseURL + "/v3/graphql")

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

		batchSize := cfg.Cron.FetchContractsBatchSize
		variables := map[string]interface{}{
			"limit": batchSize,
			"after": after,
		}

		req := graphql.NewRequest(query)
		for key, value := range variables {
			req.Var(key, value)
		}

		req.Header.Set("Authorization", "Bearer "+cfg.API.Token)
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

		if err := s.SaveContracts(ctx, cfg, respData.Contract); err != nil {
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
