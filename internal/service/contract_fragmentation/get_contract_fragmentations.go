package contract_fragmentation

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/company"
	"github.com/DACA-Project/daca-api/internal/model/export"
)

func (s *Service) GetContractFragmentations(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, int, error) {
	const op = "Service.GetContractFragmentations"

	items, err := s.repo.GetContractFragmentations(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	totalCount, err := s.repo.GetTotalContractFragmentationsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	items, err = s.EnrichContractFragmentations(ctx, items)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return items, int(totalCount), nil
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

func (s *Service) EnrichContractFragmentations(
	ctx context.Context,
	items []analysis.ContractFragmentation,
) ([]analysis.ContractFragmentation, error) {
	const op = "Service.EnrichContractFragmentations"

	if len(items) == 0 {
		return items, nil
	}

	supplierBINs := make(map[string]struct{})
	customerBINs := make(map[string]struct{})
	for _, item := range items {
		if item.SupplierBIN != "" {
			supplierBINs[item.SupplierBIN] = struct{}{}
		}
		if item.CustomerBIN != "" {
			customerBINs[item.CustomerBIN] = struct{}{}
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

	for i, item := range items {
		if supplier, exists := suppliers[item.SupplierBIN]; exists {
			items[i].Supplier = *supplier
		}
		if customer, exists := customers[item.CustomerBIN]; exists {
			items[i].Customer = *customer
		}
	}

	return items, nil
}
