package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/RomanVassilchenko/DACA/models"
	"github.com/RomanVassilchenko/DACA/pkg/db"
)

type CustomerSupplierPairService struct {
	repo *db.CustomerSupplierPairRepository
}

func NewCustomerSupplierPairService(repo *db.CustomerSupplierPairRepository) *CustomerSupplierPairService {
	return &CustomerSupplierPairService{repo: repo}
}

func (s *CustomerSupplierPairService) UpdatePairCounts(ctx context.Context, pairs []models.CustomerSupplierPair) error {
	return s.repo.UpdatePairCounts(ctx, pairs)
}

func (s *CustomerSupplierPairService) GetCommonPairs(ctx context.Context, threshold int) ([]models.CustomerSupplierPair, error) {
	return s.repo.GetCommonPairs(ctx, threshold)
}

func (s *CustomerSupplierPairService) HandleGetCommonPairs(w http.ResponseWriter, r *http.Request) {
	thresholdStr := r.URL.Query().Get("threshold")
	threshold := 5
	if thresholdStr != "" {
		t, err := strconv.Atoi(thresholdStr)
		if err == nil {
			threshold = t
		}
	}

	pairs, err := s.GetCommonPairs(r.Context(), threshold)
	if err != nil {
		http.Error(w, "Failed to fetch common pairs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(pairs); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
