package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	diffs, err := s.repo.GetContractDiffsByCustomer(ctx, customerBIN)
	if err != nil {
		return nil, err
	}

	supplierMap := make(map[string]*models.Supplier)

	for i := range diffs {
		customer, err := s.customerSupplierRepository.GetCustomerByBIN(ctx, diffs[i].CustomerBIN)
		if err != nil {
			return nil, err
		}
		diffs[i].Customer = *customer

		if supplier, exists := supplierMap[diffs[i].SupplierBIN]; exists {
			diffs[i].Supplier = *supplier
		} else {
			supplier, err := s.customerSupplierRepository.GetSupplierByBIN(ctx, diffs[i].SupplierBIN)
			if err != nil {
				return nil, err
			}
			supplierMap[diffs[i].SupplierBIN] = supplier
			diffs[i].Supplier = *supplier
		}
	}

	return diffs, nil
}

func (s *Service) GetContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	diffs, err := s.repo.GetContractDiffsBySupplier(ctx, supplierBIN)
	if err != nil {
		return nil, err
	}

	customerMap := make(map[string]*models.Customer)

	for i := range diffs {
		supplier, err := s.customerSupplierRepository.GetSupplierByBIN(ctx, diffs[i].SupplierBIN)
		if err != nil {
			return nil, err
		}
		diffs[i].Supplier = *supplier

		if customer, exists := customerMap[diffs[i].CustomerBIN]; exists {
			diffs[i].Customer = *customer
		} else {
			customer, err := s.customerSupplierRepository.GetCustomerByBIN(ctx, diffs[i].CustomerBIN)
			if err != nil {
				return nil, err
			}
			customerMap[diffs[i].CustomerBIN] = customer
			diffs[i].Customer = *customer
		}
	}

	return diffs, nil
}
