package anomalousprices

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

type CustomerSupplierRepository interface {
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

type Repository interface {
	List(context.Context, GetParams) ([]AnomalousPrice, int64, error)
	ListForExport(context.Context, GetParams) ([]AnomalousPrice, error)
	StreamForExport(context.Context, GetParams, int, func([]AnomalousPrice) error) error
	ListExportBatch(context.Context, GetParams, int64, int32) ([]AnomalousPrice, error)
	Comparison(context.Context, int64) (PriceComparison, error)
	AvailableYears(context.Context) ([]int32, error)
	ListAnomalousPricesYears(context.Context) ([]int, error)
	LastUpdatedAt(context.Context) (*time.Time, error)
}

type Service struct {
	repository                 Repository
	customerSupplierRepository CustomerSupplierRepository
	cache                      *cache.Cache
}

func NewService(
	repository Repository,

	customerSupplierRepo CustomerSupplierRepository,
	cache *cache.Cache,
) *Service {
	return &Service{
		repository:                 repository,
		customerSupplierRepository: customerSupplierRepo,
		cache:                      cache,
	}
}

func (s *Service) GetAnomalousPrices(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, int64, error) {
	results, total, err := s.repository.List(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list anomalous prices: %w", err)
	}
	results, err = s.enrichAnomalousPrices(ctx, results)
	if err != nil {
		return nil, 0, fmt.Errorf("enrich anomalous prices: %w", err)
	}
	return results, total, nil
}

func (s *Service) GetAnomalousPriceComparison(
	ctx context.Context,
	id int64,
) (PriceComparison, error) {
	result, err := s.repository.Comparison(ctx, id)
	if err != nil {
		if errors.Is(err, indicator.ErrRiskIndicatorNotFound) {
			return PriceComparison{}, apperror.NotFound(err, apperror.ReasonAnomalyNotFound)
		}
		return PriceComparison{}, fmt.Errorf("get price comparison: %w", err)
	}
	return result, nil
}

func (s *Service) enrichAnomalousPrices(
	ctx context.Context,
	prices []AnomalousPrice,
) ([]AnomalousPrice, error) {
	if len(prices) == 0 || s.customerSupplierRepository == nil {
		return prices, nil
	}

	binSet := make(map[string]struct{})
	for _, price := range prices {
		if price.SupplierBin != "" {
			binSet[price.SupplierBin] = struct{}{}
		}
		if price.CustomerBin != "" {
			binSet[price.CustomerBin] = struct{}{}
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
			return nil, fmt.Errorf("get companies by BINs: %w", err)
		}
	}

	for i, price := range prices {
		if supplier, exists := companies[price.SupplierBin]; exists {
			prices[i].Supplier = supplier
		}
		if customer, exists := companies[price.CustomerBin]; exists {
			prices[i].Customer = customer
		}
	}
	return prices, nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	years, err := s.repository.AvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("list available years: %w", err)
	}
	return years, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	lastUpdatedAt, err := s.repository.LastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("get last updated at: %w", err)
	}
	return lastUpdatedAt, nil
}

func (s *Service) GetAnomalousPricesForExport(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, error) {
	prices, err := s.repository.ListForExport(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list anomalous prices: %w", err)
	}
	return prices, nil
}

// StreamAnomalousPricesForExport hands on every anomaly the criteria match,
// in the order of the list, in batches of up to size, read in one pass.
func (s *Service) StreamAnomalousPricesForExport(
	ctx context.Context,
	params GetParams,
	size int,
	yield func([]AnomalousPrice) error,
) error {
	if err := s.repository.StreamForExport(ctx, params, size, yield); err != nil {
		return fmt.Errorf("stream anomalous prices: %w", err)
	}
	return nil
}

func (s *Service) ListExportBatch(
	ctx context.Context,
	params GetParams,
	afterID int64,
	limit int32,
) ([]AnomalousPrice, error) {
	return s.repository.ListExportBatch(ctx, params, afterID, limit)
}

func (s *Service) ListAnomalousPricesYears(ctx context.Context) ([]int, error) {
	return s.repository.ListAnomalousPricesYears(ctx)
}
