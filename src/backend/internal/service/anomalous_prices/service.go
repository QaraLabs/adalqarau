package anomalousprices

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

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
	txSource interface {
		Begin(context.Context) (pgx.Tx, error)
	}
	queries                    Queries
	queriesForTx               func(pgx.Tx) Queries
	configProvider             BusinessConfigProvider
	customerSupplierRepository CustomerSupplierRepository
	telegramService            TelegramService
	cache                      *cache.Cache
}

func NewService(
	queries Queries,
	txSource interface {
		Begin(context.Context) (pgx.Tx, error)
	},
	queriesForTx func(pgx.Tx) Queries,
	configProvider BusinessConfigProvider,
	customerSupplierRepo CustomerSupplierRepository,
	telegramService TelegramService,
	cache *cache.Cache,
) *Service {
	return &Service{
		txSource:                   txSource,
		queries:                    queries,
		queriesForTx:               queriesForTx,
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

	s.invalidateIndicatorResponseCache(ctx)

	return nil
}

func (s *Service) invalidateIndicatorResponseCache(ctx context.Context) {
	if err := s.queries.DeleteIndicatorResponseCacheByIndicator(
		ctx,
		"anomalous_prices",
	); err != nil {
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

	results, total, err := s.getAnomalousPrices(ctx, params)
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

	result, err := s.getAnomalousPriceComparison(ctx, id)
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

	if len(prices) == 0 {
		return prices, nil
	}
	if s.customerSupplierRepository == nil {
		return prices, nil
	}

	binSet := make(map[string]struct{})
	for _, p := range prices {
		if p.SupplierBin != "" {
			binSet[p.SupplierBin] = struct{}{}
		}
		if p.CustomerBin != "" {
			binSet[p.CustomerBin] = struct{}{}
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

	for i, p := range prices {
		if supplier, exists := companies[p.SupplierBin]; exists {
			prices[i].Supplier = supplier
		}
		if customer, exists := companies[p.CustomerBin]; exists {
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

	years, err := s.queries.ListAvailableAnomalousPriceYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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
