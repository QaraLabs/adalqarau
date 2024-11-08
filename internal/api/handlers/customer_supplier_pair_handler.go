package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/RomanVassilchenko/DACA/models"
	"github.com/RomanVassilchenko/DACA/pkg/db"
)

type CustomerSupplierPairService struct {
	repo *db.CustomerSupplierPairRepository
}

func NewCustomerSupplierPairService(repo *db.CustomerSupplierPairRepository) *CustomerSupplierPairService {
	return &CustomerSupplierPairService{repo: repo}
}

func (s *CustomerSupplierPairService) ProcessContractsForPairs(ctx context.Context) error {
	return s.repo.ProcessContractsForPairs(ctx)
}

func (s *CustomerSupplierPairService) SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error {
	return s.repo.SaveContractsCustomerSupplierRaw(ctx, contracts)
}

func (s *CustomerSupplierPairService) GetCommonPairs(ctx context.Context) ([]models.CustomerSupplierPair, error) {
	return s.repo.GetCommonPairs(ctx)
}

func (s *CustomerSupplierPairService) HandleGetCommonPairs(w http.ResponseWriter, r *http.Request) {
	pairs, err := s.GetCommonPairs(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch common pairs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(pairs); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
