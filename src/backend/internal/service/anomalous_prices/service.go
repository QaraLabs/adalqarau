package anomalousprices

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

//go:generate minimock -i CustomerSupplierRepository -o ./mocks -s "_mock.go"
type CustomerSupplierRepository interface {
	GetCompaniesByBINs(ctx context.Context, bins []string) (map[string]*company.Company, error)
}

//go:generate minimock -i TelegramService -o ./mocks -s "_mock.go"
type TelegramService interface {
	NotifyCloseIndicator(ctx context.Context, updateReq common.UpdateRequest) error
}

type BusinessConfigProvider interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

type Repository interface {
	List(context.Context, GetParams) ([]AnomalousPrice, int, error)
	ListExportBatch(context.Context, GetParams, int64, int32) ([]AnomalousPrice, error)
	Comparison(context.Context, int64) (PriceComparison, error)
	Process(context.Context, float64, float64, *int) error
	DeleteResponseCache(context.Context) error
	UpdateStatus(context.Context, common.UpdateRequest) error
	AvailableYears(context.Context) ([]int32, error)
	ListAnomalousPricesYears(context.Context) ([]int, error)
	LastUpdatedAt(context.Context) (*time.Time, error)
}

type Service struct {
	repository                 Repository
	configProvider             BusinessConfigProvider
	customerSupplierRepository CustomerSupplierRepository
	telegramService            TelegramService
	cache                      *cache.Cache
}

func NewService(
	repository Repository,
	configProvider BusinessConfigProvider,
	customerSupplierRepo CustomerSupplierRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		repository:                 repository,
		configProvider:             configProvider,
		customerSupplierRepository: customerSupplierRepo,
		telegramService:            telegramService,
		cache:                      cache,
	}
}

func (s *Service) ProcessAnomalousPrices(ctx context.Context) error {
	const op = "anomalous_prices.Service.ProcessAnomalousPrices"

	if err := s.ProcessAnomalousPricesForYear(ctx, nil); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) ProcessAnomalousPricesForYear(ctx context.Context, year *int) error {
	cfg := serviceconfig.DefaultBusinessConfig()
	if s.configProvider != nil {
		resolvedCfg, err := s.configProvider.GetBusinessConfig(ctx)
		if err == nil {
			cfg = resolvedCfg
		}
	}

	if err := s.repository.Process(
		ctx,
		cfg.AnomalousPricePercentageThreshold,
		cfg.AnomalousPriceMinPrice,
		year,
	); err != nil {
		return err
	}

	s.invalidateIndicatorResponseCache(ctx)
	return nil
}

func (s *Service) invalidateIndicatorResponseCache(ctx context.Context) {
	if err := s.repository.DeleteResponseCache(ctx); err != nil {
		logger.Warn(ctx, "Failed to invalidate indicator response cache",
			slog.String("indicator", "anomalous_prices"),
			logger.WithError(err),
		)
	}
}

func (s *Service) GetAnomalousPrices(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, int, error) {
	const op = "anomalous_prices.Service.GetAnomalousPrices"

	results, total, err := s.repository.List(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	results, err = s.enrichAnomalousPrices(ctx, results)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	return results, total, nil
}

func (s *Service) GetAnomalousPriceComparison(
	ctx context.Context,
	id int64,
) (PriceComparison, error) {
	const op = "anomalous_prices.Service.GetAnomalousPriceComparison"

	result, err := s.repository.Comparison(ctx, id)
	if err != nil {
		return PriceComparison{}, fmt.Errorf("%s: %w", op, err)
	}
	return result, nil
}

func (s *Service) enrichAnomalousPrices(
	ctx context.Context,
	prices []AnomalousPrice,
) ([]AnomalousPrice, error) {
	const op = "anomalous_prices.Service.enrichAnomalousPrices"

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
			return nil, fmt.Errorf("%s: %w", op, err)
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

func (s *Service) UpdateAnomalousPrice(ctx context.Context, updateRequest common.UpdateRequest) error {
	const op = "anomalous_prices.Service.UpdateAnomalousPrice"

	if err := s.repository.UpdateStatus(ctx, updateRequest); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if s.cache != nil {
		s.cache.InvalidateIndicator(ctx, "anomalous_prices")
	}
	if s.telegramService != nil {
		if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	return nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "anomalous_prices.Service.GetAvailableYears"

	years, err := s.repository.AvailableYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return years, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "anomalous_prices.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := s.repository.LastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return lastUpdatedAt, nil
}

func (s *Service) GetAnomalousPricesForExport(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, int, error) {
	const op = "anomalous_prices.Service.GetAnomalousPricesForExport"

	prices, total, err := s.repository.List(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	return prices, total, nil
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
