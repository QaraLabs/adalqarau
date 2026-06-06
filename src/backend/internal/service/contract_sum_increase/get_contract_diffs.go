package contract_sum_increase

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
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

	years, err := s.repo.GetAvailableYears(ctx)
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

	methods, err := s.repo.GetAvailableFaktTradeMethods(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, methods)
	return methods, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "contract_sum_increase.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := s.repo.GetLastUpdatedAt(ctx)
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
		} else if diff.SupplierBIN != "" {
			contractDiffs[i].Supplier = company.Company{BIN: diff.SupplierBIN}
		}
		if customer, exists := customers[diff.CustomerBIN]; exists {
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
	const op = "contract_sum_increase.Service.GetContractDiffsByRootContractID"

	logger.Debugf(
		ctx,
		"%s: START - Fetching contract diffs for rootContractID=%d",
		op,
		rootContractID,
	)

	contractDiff, err := s.repo.GetContractDiffByRootID(ctx, rootContractID)
	if err != nil {
		logger.Errorf(
			ctx,
			"%s: ERROR - Failed to get contract diff by root ID=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil, nil, err
	}

	if contractDiff == nil {
		logger.Debugf(
			ctx,
			"%s: No contract diff found for rootContractID=%d (query returned nil)",
			op,
			rootContractID,
		)
		return nil, nil, nil
	}

	logger.Debugf(
		ctx,
		"%s: Found contract diff for rootContractID=%d: ID=%d, FirstID=%d, LastID=%d, CustomerBIN=%s, SupplierBIN=%s, ContractSumDiffPercent=%v",
		op,
		rootContractID,
		contractDiff.ID,
		contractDiff.FirstID,
		contractDiff.LastID,
		contractDiff.CustomerBIN,
		contractDiff.SupplierBIN,
		contractDiff.ContractSumDiffPercent,
	)

	contracts, err := s.repo.GetContractsByRootID(ctx, rootContractID)
	if err != nil {
		logger.Errorf(
			ctx,
			"%s: ERROR - Failed to get contracts by root ID=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil, nil, err
	}

	logger.Debugf(
		ctx,
		"%s: Retrieved %d contracts for rootContractID=%d",
		op,
		len(contracts),
		rootContractID,
	)
	for i, c := range contracts {
		logger.Debugf(
			ctx,
			"%s: Contract[%d]: ID=%d, ParentID=%d, RootID=%d, ContractSum=%v, FaktSum=%v",
			op,
			i,
			c.ID,
			c.ParentID,
			c.RootID,
			c.ContractSum,
			c.FaktSum,
		)
	}

	enrichedContractDiff, err := s.EnrichSingleContractDiff(ctx, *contractDiff)
	if err != nil {
		logger.Errorf(
			ctx,
			"%s: ERROR - Failed to enrich contract diff for rootContractID=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil, nil, err
	}

	logger.Debugf(
		ctx,
		"%s: COMPLETE - Successfully processed rootContractID=%d, returning contractDiff with ID=%d and %d contracts",
		op,
		rootContractID,
		enrichedContractDiff.ID,
		len(contracts),
	)

	return &enrichedContractDiff, contracts, nil
}

func (s *Service) EnrichSingleContractDiff(
	ctx context.Context,
	contractDiff analysis.ContractDiff,
) (analysis.ContractDiff, error) {
	const op = "contract_sum_increase.Service.EnrichSingleContractDiff"

	logger.Debugf(ctx, "%s: START - Enriching contract diff ID=%d", op, contractDiff.ID)

	var supplier *company.Company
	if contractDiff.SupplierBIN != "" {
		logger.Debugf(ctx, "%s: Fetching supplier company by BIN=%s", op, contractDiff.SupplierBIN)
		supplierData, err := s.customerSupplierRepository.GetCompanyByBIN(
			ctx,
			contractDiff.SupplierBIN,
		)
		if err != nil {
			logger.Errorf(
				ctx,
				"%s: ERROR - Failed to get supplier by BIN=%s, error: %v",
				op,
				contractDiff.SupplierBIN,
				err,
			)
			return contractDiff, err
		}
		if supplierData != nil {
			supplier = supplierData
			logger.Debugf(
				ctx,
				"%s: Found supplier company for BIN=%s",
				op,
				contractDiff.SupplierBIN,
			)
		} else {
			logger.Debugf(
				ctx,
				"%s: No supplier company found for BIN=%s",
				op,
				contractDiff.SupplierBIN,
			)
		}
	}

	var customer *company.Company
	if contractDiff.CustomerBIN != "" {
		logger.Debugf(ctx, "%s: Fetching customer company by BIN=%s", op, contractDiff.CustomerBIN)
		customerData, err := s.customerSupplierRepository.GetCompanyByBIN(
			ctx,
			contractDiff.CustomerBIN,
		)
		if err != nil {
			logger.Errorf(
				ctx,
				"%s: ERROR - Failed to get customer by BIN=%s, error: %v",
				op,
				contractDiff.CustomerBIN,
				err,
			)
			return contractDiff, err
		}
		if customerData != nil {
			customer = customerData
			logger.Debugf(
				ctx,
				"%s: Found customer company for BIN=%s",
				op,
				contractDiff.CustomerBIN,
			)
		} else {
			logger.Debugf(
				ctx,
				"%s: No customer company found for BIN=%s",
				op,
				contractDiff.CustomerBIN,
			)
		}
	}

	if supplier != nil {
		contractDiff.Supplier = *supplier
	} else if contractDiff.SupplierBIN != "" {
		contractDiff.Supplier = company.Company{BIN: contractDiff.SupplierBIN}
	}
	if customer != nil {
		contractDiff.Customer = *customer
	} else if contractDiff.CustomerBIN != "" {
		contractDiff.Customer = company.Company{BIN: contractDiff.CustomerBIN}
	}

	logger.Debugf(ctx, "%s: COMPLETE - Finished enriching contract diff ID=%d", op, contractDiff.ID)

	return contractDiff, nil
}
