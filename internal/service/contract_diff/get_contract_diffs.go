package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetContractDiffs(ctx context.Context, filter models.GetIndicatorFilter) ([]models.ContractDiff, int, error) {
	contractDiffs, err := s.repo.GetContractDiffs(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalContractDiffsCount(ctx)
	if err != nil {
		return nil, 0, err
	}

	contractDiffs, err = s.EnrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, 0, err
	}

	return contractDiffs, int(totalCount), nil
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
