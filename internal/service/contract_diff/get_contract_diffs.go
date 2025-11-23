package contract_diff

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/model/export"
)

func (s *Service) GetContractDiffs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractDiff, int, error) {
	const op = "Service.GetContractDiffs"

	contractDiffs, err := s.repo.GetContractDiffs(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	totalCount, err := s.repo.GetTotalContractDiffsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	contractDiffs, err = s.EnrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return contractDiffs, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "Service.GetAvailableYears"
	years, err := s.repo.GetAvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return years, nil
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "Service.GetAvailableFaktTradeMethods"
	methods, err := s.repo.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return methods, nil
}

func (s *Service) EnrichContractDiffs(
	ctx context.Context,
	contractDiffs []analysis.ContractDiff,
) ([]analysis.ContractDiff, error) {
	const op = "Service.EnrichContractDiffs"

	// Skip enrichment if there are no contract diffs
	if len(contractDiffs) == 0 {
		return contractDiffs, nil
	}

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

	var suppliers map[string]*company.Company
	var err error
	if len(supplierBINList) > 0 {
		suppliers, err = s.customerSupplierRepository.GetCompaniesByBINs(ctx, supplierBINList)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	var customers map[string]*company.Company
	if len(customerBINList) > 0 {
		customers, err = s.customerSupplierRepository.GetCompaniesByBINs(ctx, customerBINList)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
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

func (s *Service) GetContractDiffsByRootContractID(
	ctx context.Context,
	rootContractID int64,
) (*analysis.ContractDiff, []contract.Contract, error) {
	contractDiff, err := s.repo.GetContractDiffByRootID(ctx, rootContractID)
	if err != nil {
		return nil, nil, err
	}

	if contractDiff == nil {
		return nil, nil, nil
	}

	contracts, err := s.repo.GetContractsByRootID(ctx, rootContractID)
	if err != nil {
		return nil, nil, err
	}

	enrichedContractDiff, err := s.EnrichSingleContractDiff(ctx, *contractDiff)
	if err != nil {
		return nil, nil, err
	}

	return &enrichedContractDiff, contracts, nil
}

func (s *Service) EnrichSingleContractDiff(
	ctx context.Context,
	contractDiff analysis.ContractDiff,
) (analysis.ContractDiff, error) {
	var supplier *company.Company
	if contractDiff.SupplierBIN != "" {
		supplierData, err := s.customerSupplierRepository.GetCompanyByBIN(
			ctx,
			contractDiff.SupplierBIN,
		)
		if err != nil {
			return contractDiff, err
		}
		if supplierData != nil {
			supplier = supplierData
		}
	}

	var customer *company.Company
	if contractDiff.CustomerBIN != "" {
		customerData, err := s.customerSupplierRepository.GetCompanyByBIN(
			ctx,
			contractDiff.CustomerBIN,
		)
		if err != nil {
			return contractDiff, err
		}
		if customerData != nil {
			customer = customerData
		}
	}

	if supplier != nil {
		contractDiff.Supplier = *supplier
	}
	if customer != nil {
		contractDiff.Customer = *customer
	}

	return contractDiff, nil
}
