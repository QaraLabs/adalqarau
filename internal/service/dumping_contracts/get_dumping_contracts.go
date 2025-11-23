package dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
)

func (s *Service) GetDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.DumpingContract, int, error) {
	contracts, err := s.repo.GetDumpingContracts(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	contracts, err = s.EnrichDumpingContracts(ctx, contracts)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalDumpingContractsCount(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return contracts, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	return s.repo.GetAvailableYears(ctx)
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	return s.repo.GetAvailableFaktTradeMethods(ctx)
}

func (s *Service) EnrichDumpingContracts(
	ctx context.Context,
	contracts []analysis.DumpingContract,
) ([]analysis.DumpingContract, error) {
	// Skip enrichment if there are no contracts
	if len(contracts) == 0 {
		return contracts, nil
	}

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

	var suppliers map[string]*company.Company
	var err error
	if len(supplierBINList) > 0 {
		suppliers, err = s.customerSupplierRepo.GetCompaniesByBINs(ctx, supplierBINList)
		if err != nil {
			return nil, err
		}
	}

	var customers map[string]*company.Company
	if len(customerBINList) > 0 {
		customers, err = s.customerSupplierRepo.GetCompaniesByBINs(ctx, customerBINList)
		if err != nil {
			return nil, err
		}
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
