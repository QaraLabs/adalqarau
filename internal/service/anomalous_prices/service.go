package anomalous_prices

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/repository/anomalous_prices"
	serviceconfigrepo "github.com/DACA-Project/daca-api/internal/repository/serviceconfig"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/DACA-Project/daca-api/internal/tools/retry"
)

type Service struct {
	repo       *anomalous_prices.Repository
	configRepo *serviceconfigrepo.Repository
}

func NewService(
	repo *anomalous_prices.Repository,
	configRepo *serviceconfigrepo.Repository,
) *Service {
	return &Service{
		repo:       repo,
		configRepo: configRepo,
	}
}

func (s *Service) ProcessAnomalousPrices(ctx context.Context) error {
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
		return s.repo.ProcessAnomalousPrices(ctx, cfg.AnomalousPricePercentageThreshold)
	}); processErr != nil {
		return fmt.Errorf("process anomalous prices: %w", processErr)
	}

	return nil
}

func (s *Service) GetAnomalousPrices(
	ctx context.Context,
	params anomalous_prices.GetParams,
) ([]anomalous_prices.AnomalousPrice, int, error) {
	return s.repo.GetAnomalousPrices(ctx, params)
}

func (s *Service) UpdateStatus(
	ctx context.Context,
	id int64,
	status int,
	reason *string,
	username string,
) error {
	return s.repo.UpdateStatus(ctx, id, status, reason, username)
}
