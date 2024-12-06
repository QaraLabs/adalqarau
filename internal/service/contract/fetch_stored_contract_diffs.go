package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ContractDiff, int, error) {
	contractDiffs, err := s.repo.FetchStoredContractDiffs(ctx, limit, offset, sortCriteria)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalContractDiffsCount(ctx)
	if err != nil {
		return nil, 0, err
	}

	err = s.enrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, 0, err
	}

	return contractDiffs, int(totalCount), nil
}

func (s *Service) GetAllContractDiffs(ctx context.Context) ([]models.ContractDiff, error) {
	contractDiffs, err := s.repo.GetAllContractDiffs(ctx)
	if err != nil {
		return nil, err
	}

	err = s.enrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, err
	}

	return contractDiffs, nil
}

func (s *Service) enrichContractDiffs(ctx context.Context, diffs []models.ContractDiff) error {
	customerMap := make(map[string]*models.Customer)
	supplierMap := make(map[string]*models.Supplier)

	for i := range diffs {
		if customer, exists := customerMap[diffs[i].CustomerBIN]; exists {
			diffs[i].Customer = *customer
		} else {
			customer, err := s.customerSupplierRepository.GetCustomerByBIN(ctx, diffs[i].CustomerBIN)
			if err != nil {
				return err
			}
			customerMap[diffs[i].CustomerBIN] = customer
			diffs[i].Customer = *customer
		}

		if supplier, exists := supplierMap[diffs[i].SupplierBIN]; exists {
			diffs[i].Supplier = *supplier
		} else {
			supplier, err := s.customerSupplierRepository.GetSupplierByBIN(ctx, diffs[i].SupplierBIN)
			if err != nil {
				return err
			}
			supplierMap[diffs[i].SupplierBIN] = supplier
			diffs[i].Supplier = *supplier
		}
	}

	return nil
}
