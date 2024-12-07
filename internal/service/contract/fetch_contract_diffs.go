package contract

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) FetchContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	contractDiffs, err := s.repo.FetchContractDiffsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, fmt.Errorf("s.repo.FetchContractDiffsBySupplier: %w", err)
	}
	contractDiffs, err = s.EnrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, fmt.Errorf("s.EnrichContractDiffs: %w", err)
	}
	return contractDiffs, nil
}

func (s *Service) FetchContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	contractDiffs, err := s.repo.FetchContractDiffsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, fmt.Errorf("s.repo.FetchContractDiffsByCustomer: %w", err)
	}
	contractDiffs, err = s.EnrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, fmt.Errorf("s.EnrichContractDiffs: %w", err)
	}
	return contractDiffs, nil
}

func (s *Service) EnrichContractDiffs(ctx context.Context, contractDiffs []models.ContractDiff) ([]models.ContractDiff, error) {
	supplierBINs := make(map[string]struct{})
	customerBINs := make(map[string]struct{})
	for _, diff := range contractDiffs {
		if diff.SupplierBIN != "" {
			supplierBINs[diff.SupplierBIN] = struct{}{}
		}
		if diff.CustomerBIN != "" {
			customerBINs[diff.CustomerBIN] = struct{}{}
		}
	}

	supplierBINList := make([]string, 0, len(supplierBINs))
	for bin := range supplierBINs {
		supplierBINList = append(supplierBINList, bin)
	}

	customerBINList := make([]string, 0, len(customerBINs))
	for bin := range customerBINs {
		customerBINList = append(customerBINList, bin)
	}

	suppliers, err := s.customerSupplierRepository.GetSuppliersByBINs(ctx, supplierBINList)
	if err != nil {
		return nil, err
	}

	customers, err := s.customerSupplierRepository.GetCustomersByBINs(ctx, customerBINList)
	if err != nil {
		return nil, err
	}

	for i, diff := range contractDiffs {
		if supplier, exists := suppliers[diff.SupplierBIN]; exists {
			contractDiffs[i].Supplier = *supplier
		}
		if customer, exists := customers[diff.CustomerBIN]; exists {
			contractDiffs[i].Customer = *customer
		}
	}

	return contractDiffs, nil
}
