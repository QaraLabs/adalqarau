package minimal_dumping_contracts

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/export"
)

func (s *Service) GetMinimalDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.MinimalDumpingContract, int, error) {
	contracts, err := s.repo.GetMinimalDumpingContracts(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get minimal dumping contracts: %w", err)
	}

	contracts, err = s.EnrichMinimalDumpingContracts(ctx, contracts)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalMinimalDumpingContractsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get total count: %w", err)
	}

	return contracts, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	years, err := s.repo.GetAvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get available years: %w", err)
	}
	return years, nil
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	methods, err := s.repo.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get available fakt trade methods: %w", err)
	}
	return methods, nil
}

func (s *Service) EnrichMinimalDumpingContracts(
	ctx context.Context,
	contracts []analysis.MinimalDumpingContract,
) ([]analysis.MinimalDumpingContract, error) {
	supplierBINs := make(map[string]struct{})
	customerBINs := make(map[string]struct{})
	for _, contract := range contracts {
		if contract.SupplierBIN != "" {
			supplierBINs[contract.SupplierBIN] = struct{}{}
		}
		if contract.CustomerBIN != "" {
			customerBINs[contract.CustomerBIN] = struct{}{}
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

	suppliers, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, supplierBINList)
	if err != nil {
		return nil, err
	}

	customers, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, customerBINList)
	if err != nil {
		return nil, err
	}

	for i, pair := range contracts {
		if supplier, exists := suppliers[pair.SupplierBIN]; exists {
			contracts[i].Supplier = *supplier
		}
		if customer, exists := customers[pair.CustomerBIN]; exists {
			contracts[i].Customer = *customer
		}
	}

	return contracts, nil
}
