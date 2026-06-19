package superdumping

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

func (s *Service) GetDumpingContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.DumpingContract, int, error) {
	const op = "super_dumping.Service.GetDumpingContracts"

	cacheKey := cache.GenerateKey("super_dumping:get", filter)
	var cached struct {
		Contracts []analysis.DumpingContract
		Count     int
	}
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached.Contracts, cached.Count, nil
	}

	contracts, err := s.getDumpingContracts(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	contracts, err = s.EnrichDumpingContracts(ctx, contracts)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	totalCount, err := s.getTotalDumpingContractsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, struct {
		Contracts []analysis.DumpingContract
		Count     int
	}{
		Contracts: contracts,
		Count:     int(totalCount),
	})

	return contracts, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "super_dumping.Service.GetAvailableYears"

	cacheKey := cache.GenerateKey("super_dumping:available_years", nil)
	var cached []int32
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	years, err := s.queries.GetAvailableYearsSuperDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, years)
	return years, nil
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "super_dumping.Service.GetAvailableFaktTradeMethods"

	cacheKey := cache.GenerateKey("super_dumping:available_trade_methods", nil)
	var cached []string
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	methods, err := s.queries.GetAvailableTradeMethodsSuperDumping(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, methods)
	return methods, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "super_dumping.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := getLastUpdatedAt(ctx, superDumpingJobName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}

func (s *Service) EnrichDumpingContracts(
	ctx context.Context,
	contracts []analysis.DumpingContract,
) ([]analysis.DumpingContract, error) {
	const op = "super_dumping.Service.EnrichDumpingContracts"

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
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	var customers map[string]*company.Company
	if len(customerBINList) > 0 {
		customers, err = s.customerSupplierRepo.GetCompaniesByBINs(ctx, customerBINList)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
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
