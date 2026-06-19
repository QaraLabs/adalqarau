package acceleratedpayments

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

func (s *Service) GetProblematicContracts(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ProblematicContract, int, error) {
	const op = "accelerated_payments.Service.GetProblematicContracts"

	cacheKey := cache.GenerateKey("accelerated_payments:get", filter)
	var cached struct {
		Contracts []analysis.ProblematicContract
		Count     int
	}
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached.Contracts, cached.Count, nil
	}

	contracts, err := s.getProblematicContracts(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	contracts, err = s.EnrichProblematicContracts(ctx, contracts)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	totalCount, err := s.getTotalProblematicContractsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, struct {
		Contracts []analysis.ProblematicContract
		Count     int
	}{
		Contracts: contracts,
		Count:     int(totalCount),
	})

	return contracts, int(totalCount), nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "accelerated_payments.Service.GetAvailableYears"

	cacheKey := cache.GenerateKey("accelerated_payments:available_years", nil)
	var cached []int32
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	years, err := s.queries.GetAvailableYearsAcceleratedPayments(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, years)
	return years, nil
}

func (s *Service) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "accelerated_payments.Service.GetAvailableFaktTradeMethods"

	cacheKey := cache.GenerateKey("accelerated_payments:available_trade_methods", nil)
	var cached []string
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	methods, err := s.queries.GetAvailableTradeMethodsAcceleratedPayments(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, methods)
	return methods, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "accelerated_payments.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := getLastUpdatedAt(ctx, acceleratedPaymentsJobName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}

func (s *Service) EnrichProblematicContracts(
	ctx context.Context,
	contracts []analysis.ProblematicContract,
) ([]analysis.ProblematicContract, error) {
	const op = "accelerated_payments.Service.EnrichProblematicContracts"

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
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	customers, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, customerBINList)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	for i, pair := range contracts {
		if supplier, exists := suppliers[pair.SupplierBIN]; exists {
			contracts[i].Supplier = *supplier
		} else if pair.SupplierBIN != "" {
			contracts[i].Supplier = company.Company{BIN: pair.SupplierBIN}
		}
		if customer, exists := customers[pair.CustomerBIN]; exists {
			contracts[i].Customer = *customer
		} else if pair.CustomerBIN != "" {
			contracts[i].Customer = company.Company{BIN: pair.CustomerBIN}
		}
	}

	return contracts, nil
}
