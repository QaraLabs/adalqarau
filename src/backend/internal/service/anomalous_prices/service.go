package anomalous_prices

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/anomalous_prices"
	serviceconfigrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/serviceconfig"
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

type Service struct {
	repo                       *anomalous_prices.Repository
	configRepo                 *serviceconfigrepo.Repository
	customerSupplierRepository CustomerSupplierRepository
	telegramService            TelegramService
	cache                      *cache.Cache
}

func NewService(
	repo *anomalous_prices.Repository,
	configRepo *serviceconfigrepo.Repository,
	customerSupplierRepo CustomerSupplierRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		repo:                       repo,
		configRepo:                 configRepo,
		customerSupplierRepository: customerSupplierRepo,
		telegramService:            telegramService,
		cache:                      cache,
	}
}

func (s *Service) ProcessAnomalousPrices(ctx context.Context) error {
	return s.ProcessAnomalousPricesForYear(ctx, nil)
}

func (s *Service) ProcessAnomalousPricesForYear(ctx context.Context, year *int) error {
	cfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		cfg = serviceconfig.DefaultBusinessConfig()
	}

	retrier := retry.New(retry.Config{
		MaxRetries:    retry.DefaultMaxRetries,
		BaseDelay:     retry.DefaultBaseDelayMs,
		MaxDelay:      retry.DefaultMaxDelaySeconds,
		BackoffFactor: retry.DefaultBackoffFactor,
		OnRetry: func(n uint, err error) {
			logger.Warn(ctx, "Retrying process anomalous prices",
				"attempt", n,
				"error", err.Error(),
			)
		},
	})

	if processErr := retrier.Do(ctx, func(ctx context.Context) error {
		return s.repo.ProcessAnomalousPrices(ctx, cfg.AnomalousPricePercentageThreshold, cfg.AnomalousPriceMinPrice, year)
	}); processErr != nil {
		return fmt.Errorf("process anomalous prices: %w", processErr)
	}

	return nil
}

func (s *Service) GetAnomalousPrices(
	ctx context.Context,
	params anomalous_prices.GetParams,
) ([]anomalous_prices.AnomalousPrice, int, error) {
	const op = "Service.GetAnomalousPrices"

	cacheKey := cache.GenerateKey("anomalous_prices:get", params)
	var cached struct {
		Prices []anomalous_prices.AnomalousPrice
		Total  int
	}
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached.Prices, cached.Total, nil
	}

	results, total, err := s.repo.GetAnomalousPrices(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	results, err = s.enrichAnomalousPrices(ctx, results)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	_ = s.cache.Set(ctx, cacheKey, struct {
		Prices []anomalous_prices.AnomalousPrice
		Total  int
	}{results, total})

	return results, total, nil
}

func (s *Service) enrichAnomalousPrices(
	ctx context.Context,
	prices []anomalous_prices.AnomalousPrice,
) ([]anomalous_prices.AnomalousPrice, error) {
	const op = "Service.enrichAnomalousPrices"

	if len(prices) == 0 {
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
	if err := s.repo.UpdateStatus(
		ctx,
		updateRequest.IndicatorID,
		int(updateRequest.Status),
		updateRequest.Reason,
		updateRequest.Login,
	); err != nil {
		return err
	}

	_ = s.cache.Invalidate(ctx, "daca:anomalous_prices:*")
	_ = s.cache.Invalidate(ctx, "daca:visualization:*")
	_ = s.cache.Invalidate(ctx, "daca:home:*")

	if err := s.telegramService.NotifyCloseIndicator(ctx, updateRequest); err != nil {
		return err
	}

	return nil
}

func (s *Service) GetAvailableYears(ctx context.Context) ([]int32, error) {
	cacheKey := cache.GenerateKey("anomalous_prices:available_years", nil)
	var cached []int32
	if found, _ := s.cache.Get(ctx, cacheKey, &cached); found {
		return cached, nil
	}

	years, err := s.repo.GetAvailableYears(ctx)
	if err != nil {
		return nil, err
	}

	_ = s.cache.Set(ctx, cacheKey, years)
	return years, nil
}

func (s *Service) GetLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return s.repo.GetLastUpdatedAt(ctx)
}

// GetAnomalousPricesForExport returns anomalous prices without company enrichment.
// Used for Excel exports where only BINs are needed, not company names.
func (s *Service) GetAnomalousPricesForExport(
	ctx context.Context,
	params anomalous_prices.GetParams,
) ([]anomalous_prices.AnomalousPrice, int, error) {
	return s.repo.GetAnomalousPrices(ctx, params)
}
