package service

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

func (s *Service) GetCustomerSupplierPairs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.CustomerSupplierPair, int, error) {
	const op = "service.Service.GetCustomerSupplierPairs"

	cacheKey := cache.GenerateKey("partnership_intensity:get", filter)
	var cached struct {
		Pairs []analysis.CustomerSupplierPair
		Count int
	}
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached.Pairs, cached.Count, nil
	}

	customerSupplierPairs, err := s.repo.GetCustomerSupplierPairs(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	customerSupplierPairs, err = s.EnrichCustomerSupplierPairs(ctx, customerSupplierPairs)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	totalCount, err := s.repo.GetTotalCustomerSupplierPairsCount(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, struct {
		Pairs []analysis.CustomerSupplierPair
		Count int
	}{
		Pairs: customerSupplierPairs,
		Count: int(totalCount),
	})

	return customerSupplierPairs, int(totalCount), nil
}

func (s *Service) EnrichCustomerSupplierPairs(
	ctx context.Context,
	pairs []analysis.CustomerSupplierPair,
) ([]analysis.CustomerSupplierPair, error) {
	const op = "service.Service.EnrichCustomerSupplierPairs"

	supplierBINs := make(map[string]struct{})
	customerBINs := make(map[string]struct{})
	for _, pair := range pairs {
		if pair.SupplierBIN != "" {
			supplierBINs[pair.SupplierBIN] = struct{}{}
		}
		if pair.CustomerBIN != "" {
			customerBINs[pair.CustomerBIN] = struct{}{}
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

	for i, pair := range pairs {
		if supplier, exists := suppliers[pair.SupplierBIN]; exists {
			pairs[i].Supplier = *supplier
		} else if pair.SupplierBIN != "" {
			pairs[i].Supplier = company.Company{BIN: pair.SupplierBIN}
		}
		if customer, exists := customers[pair.CustomerBIN]; exists {
			pairs[i].Customer = *customer
		} else if pair.CustomerBIN != "" {
			pairs[i].Customer = company.Company{BIN: pair.CustomerBIN}
		}

		// Convert percentages from 0-1 range to 0-100 range
		pairs[i].CustomerPercentage *= 100
		pairs[i].SupplierPercentage *= 100
	}

	return pairs, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "service.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := s.repo.GetLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}
