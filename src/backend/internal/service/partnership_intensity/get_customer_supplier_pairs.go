package service

import (
	"context"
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
		return nil, 0, err
	}

	customerSupplierPairs, err = s.EnrichCustomerSupplierPairs(ctx, customerSupplierPairs)
	if err != nil {
		return nil, 0, err
	}

	totalCount, err := s.repo.GetTotalCustomerSupplierPairsCount(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	_ = s.cache.Set(ctx, cacheKey, struct {
		Pairs []analysis.CustomerSupplierPair
		Count int
	}{customerSupplierPairs, int(totalCount)})

	return customerSupplierPairs, int(totalCount), nil
}

func (s *Service) EnrichCustomerSupplierPairs(
	ctx context.Context,
	pairs []analysis.CustomerSupplierPair,
) ([]analysis.CustomerSupplierPair, error) {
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
		return nil, err
	}

	customers, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, customerBINList)
	if err != nil {
		return nil, err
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
	return s.repo.GetLastUpdatedAt(ctx)
}
