package service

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

func (s *Service) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.CustomerSupplierPair, error) {
	return s.repository.ListExportBatch(ctx, filter, afterID, limit)
}

func (s *Service) GetCustomerSupplierPairs(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.CustomerSupplierPair, int, error) {
	const op = "service.Service.GetCustomerSupplierPairs"
	key := cache.GenerateKey("partnership_intensity:get", filter)
	var cached struct {
		Pairs []analysis.CustomerSupplierPair
		Count int
	}
	if found, _ := s.cache.Get(ctx, key, &cached); found {
		return cached.Pairs, cached.Count, nil
	}
	pairs, total, err := s.repository.List(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	pairs, err = s.EnrichCustomerSupplierPairs(ctx, pairs)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	_ = s.cache.Set(ctx, key, struct {
		Pairs []analysis.CustomerSupplierPair
		Count int
	}{pairs, int(total)})
	return pairs, int(total), nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return s.repository.GetLastUpdatedAt(ctx)
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	return s.repository.GetAvailableYears(ctx)
}

func (s *Service) EnrichCustomerSupplierPairs(
	ctx context.Context,
	pairs []analysis.CustomerSupplierPair,
) ([]analysis.CustomerSupplierPair, error) {
	const op = "service.Service.EnrichCustomerSupplierPairs"

	if len(pairs) == 0 || s.customerSupplierRepo == nil {
		return pairs, nil
	}

	bins := make(map[string]struct{})
	for _, pair := range pairs {
		if pair.SupplierBIN != "" {
			bins[pair.SupplierBIN] = struct{}{}
		}
		if pair.CustomerBIN != "" {
			bins[pair.CustomerBIN] = struct{}{}
		}
	}

	binList := make([]string, 0, len(bins))
	for bin := range bins {
		binList = append(binList, bin)
	}
	sort.Strings(binList)

	companies := make(map[string]*company.Company)
	if len(binList) > 0 {
		var err error
		companies, err = s.customerSupplierRepo.GetCompaniesByBINs(ctx, binList)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	for i, pair := range pairs {
		if supplier, exists := companies[pair.SupplierBIN]; exists {
			pairs[i].Supplier = *supplier
		} else if pair.SupplierBIN != "" {
			pairs[i].Supplier = company.Company{BIN: pair.SupplierBIN}
		}
		if customer, exists := companies[pair.CustomerBIN]; exists {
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
