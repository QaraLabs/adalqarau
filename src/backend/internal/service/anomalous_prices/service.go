package anomalousprices

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/retry"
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

type Service struct {
	pool                       *pgxpool.Pool
	queries                    *db.Queries
	configProvider             BusinessConfigProvider
	customerSupplierRepository CustomerSupplierRepository
	telegramService            TelegramService
	cache                      *cache.Cache
}

func NewService(
	pool *pgxpool.Pool,
	configProvider BusinessConfigProvider,
	customerSupplierRepo CustomerSupplierRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		pool:                       pool,
		queries:                    db.New(pool),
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
	const op = "anomalous_prices.Service.ProcessAnomalousPricesForYear"

	cfg := serviceconfig.DefaultBusinessConfig()
	if s.configProvider != nil {
		resolvedCfg, err := s.configProvider.GetBusinessConfig(ctx)
		if err == nil {
			cfg = resolvedCfg
		}
	}

	retrier := retry.New(retry.Config{
		MaxRetries:    retry.DefaultMaxRetries,
		BaseDelay:     retry.DefaultBaseDelayMs,
		MaxDelay:      retry.DefaultMaxDelaySeconds,
		BackoffFactor: retry.DefaultBackoffFactor,
		OnRetry: func(n uint, err error) {
			logger.Warn(ctx, "Retrying process anomalous prices",
				slog.String("operation", op),
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if processErr := retrier.Do(ctx, func(ctx context.Context) error {
		return s.processAnomalousPrices(
			ctx,
			cfg.AnomalousPricePercentageThreshold,
			cfg.AnomalousPriceMinPrice,
			year,
		)
	}); processErr != nil {
		return fmt.Errorf("process anomalous prices: %w", processErr)
	}

	return nil
}

func (s *Service) GetAnomalousPrices(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, int, error) {
	const op = "anomalous_prices.Service.GetAnomalousPrices"

	cacheKey := cache.GenerateKey("anomalous_prices:get", params)
	var cached struct {
		Prices []AnomalousPrice
		Total  int
	}
	if s.cache != nil {
		if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
			return cached.Prices, cached.Total, nil
		}
	}

	results, total, err := s.getAnomalousPrices(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	results, err = s.enrichAnomalousPrices(ctx, results)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	if s.cache == nil {
		return results, total, nil
	}

	_ = s.cache.Set(ctx, cacheKey, struct {
		Prices []AnomalousPrice
		Total  int
	}{
		Prices: results,
		Total:  total,
	})

	return results, total, nil
}

func (s *Service) enrichAnomalousPrices(
	ctx context.Context,
	prices []AnomalousPrice,
) ([]AnomalousPrice, error) {
	const op = "anomalous_prices.Service.enrichAnomalousPrices"

	if len(prices) == 0 {
		return prices, nil
	}
	if s.customerSupplierRepository == nil {
		return prices, nil
	}

	// Collect unique BINs
	supplierBINs := make(map[string]struct{})
	customerBINs := make(map[string]struct{})
	for _, p := range prices {
		if p.SupplierBin != "" {
			supplierBINs[p.SupplierBin] = struct{}{}
		}
		if p.CustomerBin != "" {
			customerBINs[p.CustomerBin] = struct{}{}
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

	for i, p := range prices {
		if supplier, exists := suppliers[p.SupplierBin]; exists {
			prices[i].Supplier = supplier
		}
		if customer, exists := customers[p.CustomerBin]; exists {
			prices[i].Customer = customer
		}
	}

	return prices, nil
}

func (s *Service) UpdateAnomalousPrice(
	ctx context.Context,
	updateRequest common.UpdateRequest,
) error {
	const op = "anomalous_prices.Service.UpdateAnomalousPrice"

	if err := s.updateStatus(
		ctx,
		updateRequest.IndicatorID,
		int(updateRequest.Status),
		updateRequest.Reason,
		updateRequest.Login,
	); err != nil {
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

	cacheKey := cache.GenerateKey("anomalous_prices:available_years", nil)
	var cached []int32
	if s.cache != nil {
		if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
			return cached, nil
		}
	}

	years, err := s.queries.ListAvailableAnomalousPriceYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, years)
	}
	return years, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	const op = "anomalous_prices.Service.GetLastUpdatedAt"

	lastUpdatedAt, err := s.getLastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return lastUpdatedAt, nil
}

// GetAnomalousPricesForExport returns anomalous prices without company enrichment.
// Used for Excel exports where only BINs are needed, not company names.
func (s *Service) GetAnomalousPricesForExport(
	ctx context.Context,
	params GetParams,
) ([]AnomalousPrice, int, error) {
	const op = "anomalous_prices.Service.GetAnomalousPricesForExport"

	prices, total, err := s.getAnomalousPrices(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return prices, total, nil
}
