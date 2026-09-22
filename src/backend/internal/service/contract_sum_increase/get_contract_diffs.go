package contractsumincrease

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

func (s *Service) GetContractDiffs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractDiff, int, error) {
	const op = "contract_sum_increase.Service.GetContractDiffs"

	// Try cache first
	cacheKey := cache.GenerateKey("contract_sum_increase:get_diffs", filter)
	var cached struct {
		Diffs []analysis.ContractDiff
		Count int
	}
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached.Diffs, cached.Count, nil
	}

	contractDiffs, err := s.repository.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	totalCount, err := s.repository.Count(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	contractDiffs, err = s.EnrichContractDiffs(ctx, contractDiffs)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	// Cache result
	_ = s.cache.Set(ctx, cacheKey, struct {
		Diffs []analysis.ContractDiff
		Count int
	}{
		Diffs: contractDiffs,
		Count: int(totalCount),
	})

	return contractDiffs, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "contract_sum_increase.Service.GetAvailableYears"

	// Try cache first
	cacheKey := cache.GenerateKey("contract_sum_increase:available_years", nil)
	var cached []int32
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	years, err := s.repository.AvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, years)
	return years, nil
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "contract_sum_increase.Service.GetAvailableFaktTradeMethods"

	// Try cache first
	cacheKey := cache.GenerateKey("contract_sum_increase:available_trade_methods", nil)
	var cached []string
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	methods, err := s.repository.AvailableTradeMethods(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, methods)
	return methods, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_sum_increase.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := s.repository.LastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}

func (s *Service) EnrichContractDiffs(
	ctx context.Context,
	contractDiffs []analysis.ContractDiff,
) ([]analysis.ContractDiff, error) {
	const op = "contract_sum_increase.Service.EnrichContractDiffs"

	// Skip enrichment if there are no contract diffs
	if len(contractDiffs) == 0 {
		return contractDiffs, nil
	}

	binSet := make(map[string]struct{})
	for _, diff := range contractDiffs {
		if diff.SupplierBIN != "" {
			binSet[diff.SupplierBIN] = struct{}{}
		}
		if diff.CustomerBIN != "" {
			binSet[diff.CustomerBIN] = struct{}{}
		}
	}

	bins := make([]string, 0, len(binSet))
	for bin := range binSet {
		bins = append(bins, bin)
	}

	companies := map[string]*company.Company{}
	if len(bins) > 0 {
		var err error
		companies, err = s.customerSupplierRepository.GetCompaniesByBINs(ctx, bins)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	for i, diff := range contractDiffs {
		if supplier, exists := companies[diff.SupplierBIN]; exists {
			contractDiffs[i].Supplier = *supplier
		} else if diff.SupplierBIN != "" {
			contractDiffs[i].Supplier = company.Company{BIN: diff.SupplierBIN}
		}
		if customer, exists := companies[diff.CustomerBIN]; exists {
			contractDiffs[i].Customer = *customer
		} else if diff.CustomerBIN != "" {
			contractDiffs[i].Customer = company.Company{BIN: diff.CustomerBIN}
		}
	}

	return contractDiffs, nil
}

func (s *Service) GetContractDiffsByRootContractID(
	ctx context.Context,
	rootContractID int64,
) (*analysis.ContractDiff, []contract.Contract, error) {
	contractDiff, err := s.repository.GetByRootID(ctx, rootContractID)
	if err != nil {
		return nil, nil, fmt.Errorf("get contract diff for root %d: %w", rootContractID, err)
	}
	if contractDiff == nil {
		return nil, nil, nil
	}

	contracts, err := s.repository.ContractsByRootID(ctx, rootContractID)
	if err != nil {
		return nil, nil, fmt.Errorf("get contracts for root %d: %w", rootContractID, err)
	}

	enrichedContractDiff, err := s.EnrichSingleContractDiff(ctx, *contractDiff)
	if err != nil {
		return nil, nil, fmt.Errorf("enrich contract diff for root %d: %w", rootContractID, err)
	}

	return &enrichedContractDiff, contracts, nil
}

func (s *Service) EnrichSingleContractDiff(
	ctx context.Context,
	contractDiff analysis.ContractDiff,
) (analysis.ContractDiff, error) {
	enriched := contractDiff
	if contractDiff.SupplierBIN != "" {
		supplier, err := s.customerSupplierRepository.GetCompanyByBIN(ctx, contractDiff.SupplierBIN)
		if err != nil {
			return contractDiff, fmt.Errorf("get supplier %s: %w", contractDiff.SupplierBIN, err)
		}
		if supplier != nil {
			enriched.Supplier = *supplier
		} else {
			enriched.Supplier = company.Company{BIN: contractDiff.SupplierBIN}
		}
	}

	if contractDiff.CustomerBIN != "" {
		customer, err := s.customerSupplierRepository.GetCompanyByBIN(ctx, contractDiff.CustomerBIN)
		if err != nil {
			return contractDiff, fmt.Errorf("get customer %s: %w", contractDiff.CustomerBIN, err)
		}
		if customer != nil {
			enriched.Customer = *customer
		} else {
			enriched.Customer = company.Company{BIN: contractDiff.CustomerBIN}
		}
	}

	return enriched, nil
}
