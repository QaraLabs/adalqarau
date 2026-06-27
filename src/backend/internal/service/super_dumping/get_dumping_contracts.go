package superdumping

import (
	"context"
	"fmt"
	"sort"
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

	lastUpdatedAt, err := s.getLastUpdatedAt(ctx)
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

	bins := make(map[string]struct{})
	for _, contract := range contracts {
		if contract.SupplierBIN != "" {
			bins[contract.SupplierBIN] = struct{}{}
		}
		if contract.CustomerBIN != "" {
			bins[contract.CustomerBIN] = struct{}{}
		}
	}

	binList := make([]string, 0, len(bins))
	for bin := range bins {
		binList = append(binList, bin)
	}
	sort.Strings(binList)

	companies := map[string]*company.Company{}
	if len(binList) > 0 {
		var err error
		companies, err = s.customerSupplierRepo.GetCompaniesByBINs(ctx, binList)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	for i, pair := range contracts {
		if supplier, exists := companies[pair.SupplierBIN]; exists {
			contracts[i].Supplier = *supplier
		}
		if customer, exists := companies[pair.CustomerBIN]; exists {
			contracts[i].Customer = *customer
		}
	}

	return contracts, nil
}
