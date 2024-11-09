package service

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/RomanVassilchenko/DACA/internal/models"
	"github.com/gorilla/mux"
)

type CustomerSupplierPairRepository interface {
	ProcessContractsForPairs(ctx context.Context) error
	SaveContractsCustomerSupplierRaw(ctx context.Context, contracts models.ContractsCustomerSupplierRaw) error
	GetCommonPairs(ctx context.Context) ([]models.CustomerSupplierPair, error)
	DeleteCustomerSupplierPair(ctx context.Context, id int64) error
}

type CustomerSupplierPairService struct {
	repo CustomerSupplierPairRepository
}

func NewCustomerSupplierPairService(repo CustomerSupplierPairRepository) *CustomerSupplierPairService {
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

func (s *CustomerSupplierPairService) HandleCustomerSupplierPairRequest(w http.ResponseWriter, r *http.Request) {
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

func (s *CustomerSupplierPairService) HandleDeleteCustomerSupplierPair(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if err := s.repo.DeleteCustomerSupplierPair(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete customer-supplier pair", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
