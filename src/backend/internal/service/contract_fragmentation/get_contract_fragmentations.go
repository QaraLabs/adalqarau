package contractfragmentation

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

func (s *Service) GetContractFragmentations(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractFragmentation, int, error) {
	const op = "contract_fragmentation.Service.GetContractFragmentations"

	// Try cache first
	cacheKey := cache.GenerateKey("contract_fragmentation:get", filter)
	var cached struct {
		Items []analysis.ContractFragmentation
		Count int
	}
	if s.cache != nil {
		if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
			return cached.Items, cached.Count, nil
		}
	}

	items, err := s.getContractFragmentations(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	totalCount, err := s.getTotalContractFragmentationsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	items, err = s.EnrichContractFragmentations(ctx, items)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	cfg := serviceconfig.DefaultBusinessConfig()
	if s.configRepo != nil {
		resolvedCfg, cfgErr := s.configRepo.GetBusinessConfig(ctx)
		if cfgErr == nil {
			cfg = resolvedCfg
		}
	}

	if cfg.ContractFragmentationMinSum == 0 {
		cfg.ContractFragmentationMinSum = serviceconfig.DefaultContractFragmentationMinSum
	}
	if cfg.ContractFragmentationMaxSum == 0 {
		cfg.ContractFragmentationMaxSum = serviceconfig.DefaultContractFragmentationMaxSum
	}

	if len(items) > 0 {
		ids := make([]int64, 0, len(items))
		for _, item := range items {
			ids = append(ids, item.ID)
		}

		contractsByID, contractsErr := s.getContractFragmentationContracts(
			ctx,
			ids,
			cfg.ContractFragmentationMinSum,
			cfg.ContractFragmentationMaxSum,
		)
		if contractsErr != nil {
			return nil, 0, fmt.Errorf("%s: %w", op, contractsErr)
		}

		for i := range items {
			items[i].Contracts = contractsByID[items[i].ID]
		}
	}

	if s.cache == nil {
		return items, int(totalCount), nil
	}

	_ = s.cache.Set(ctx, cacheKey, struct {
		Items []analysis.ContractFragmentation
		Count int
	}{
		Items: items,
		Count: int(totalCount),
	})

	return items, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "contract_fragmentation.Service.GetAvailableYears"

	cacheKey := cache.GenerateKey("contract_fragmentation:available_years", nil)
	var cached []int32
	if s.cache != nil {
		if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
			return cached, nil
		}
	}

	years, err := s.getAvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, years)
	}
	return years, nil
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "contract_fragmentation.Service.GetAvailableFaktTradeMethods"

	cacheKey := cache.GenerateKey("contract_fragmentation:available_trade_methods", nil)
	var cached []string
	if s.cache != nil {
		if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
			return cached, nil
		}
	}

	methods, err := s.getAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, methods)
	}
	return methods, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_fragmentation.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := s.getLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}

func (s *Service) EnrichContractFragmentations(
	ctx context.Context,
	items []analysis.ContractFragmentation,
) ([]analysis.ContractFragmentation, error) {
	const op = "contract_fragmentation.Service.EnrichContractFragmentations"

	if len(items) == 0 {
		return items, nil
	}
	if s.customerSupplierRepository == nil {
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
		} else if item.SupplierBIN != "" {
			items[i].Supplier = company.Company{BIN: item.SupplierBIN}
		}
		if customer, exists := customers[item.CustomerBIN]; exists {
			items[i].Customer = *customer
		} else if item.CustomerBIN != "" {
			items[i].Customer = company.Company{BIN: item.CustomerBIN}
		}
	}

	return items, nil
}
