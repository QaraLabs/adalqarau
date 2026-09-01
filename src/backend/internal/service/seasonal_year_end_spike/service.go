package seasonalyearendspike

import (
	"context"
	"fmt"
	"time"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	modelconfig "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

const (
	businessTimezone = "Asia/Almaty"
	minPaymentDate   = "2000-01-01"
)

type Repository interface {
	ListSeasonal(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error)
	ProcessSeasonal(context.Context, indicatormodel.SeasonalProcessInput) (int32, error)
	LastUpdated(context.Context, string) (*time.Time, error)
}

type ConfigRepository interface {
	GetByKey(context.Context, string) (*modelconfig.ServiceConfig, error)
}

type Service struct {
	repository Repository
	configRepo ConfigRepository
}

func NewService(repository Repository, configRepo ConfigRepository) *Service {
	return &Service{repository: repository, configRepo: configRepo}
}

func (s *Service) List(ctx context.Context, filter indicatormodel.RiskListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error) {
	return s.repository.ListSeasonal(ctx, filter)
}

func (s *Service) Process(ctx context.Context) (int32, *time.Time, error) {
	minDate, asOfExclusive, err := PaymentWindow(time.Now())
	if err != nil {
		return 0, nil, fmt.Errorf("seasonal year-end spike payment window: %w", err)
	}
	minTotalSum, err := configFloat(ctx, s.configRepo, modelconfig.KeySeasonalYearEndMinTotalSum, modelconfig.DefaultSeasonalYearEndMinTotalSum)
	if err != nil {
		return 0, nil, err
	}
	minPaymentCount, err := configInt(ctx, s.configRepo, modelconfig.KeySeasonalYearEndMinPaymentCount, modelconfig.DefaultSeasonalYearEndMinPaymentCount)
	if err != nil {
		return 0, nil, err
	}
	decemberShare, err := configFloat(ctx, s.configRepo, modelconfig.KeySeasonalYearEndDecemberShareThreshold, modelconfig.DefaultSeasonalYearEndDecemberShareThreshold)
	if err != nil {
		return 0, nil, err
	}
	count, err := s.repository.ProcessSeasonal(ctx, indicatormodel.SeasonalProcessInput{
		BusinessTimezone: businessTimezone, MinPaymentDate: minDate,
		AsOfExclusive:          asOfExclusive,
		MinTotalSum:            minTotalSum,
		MinPaymentCount:        int32(minPaymentCount),
		DecemberShareThreshold: decemberShare,
	})
	if err != nil {
		return 0, nil, err
	}
	updatedAt, err := s.LastUpdated(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("seasonal year-end spike last updated: %w", err)
	}
	return count, updatedAt, nil
}

func (s *Service) LastUpdated(ctx context.Context) (*time.Time, error) {
	return s.repository.LastUpdated(ctx, indicatormodel.KeySeasonalYearEndSpike)
}

func PaymentWindow(now time.Time) (time.Time, time.Time, error) {
	location, err := time.LoadLocation(businessTimezone)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("load business timezone: %w", err)
	}
	minimum, err := time.Parse(time.DateOnly, minPaymentDate)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse minimum payment date: %w", err)
	}
	businessDate := now.In(location)
	asOfExclusive := time.Date(businessDate.Year(), businessDate.Month(), businessDate.Day()+1, 0, 0, 0, 0, location)
	return minimum, asOfExclusive, nil
}

func configInt(ctx context.Context, repository ConfigRepository, key string, fallback int) (int, error) {
	if repository == nil {
		return fallback, nil
	}
	value, err := repository.GetByKey(ctx, key)
	if err != nil || value == nil {
		return fallback, nil
	}
	parsed, err := value.AsInt()
	if err != nil {
		return 0, fmt.Errorf("seasonal year-end spike config: %w", err)
	}
	return int(parsed), nil
}

func configFloat(ctx context.Context, repository ConfigRepository, key string, fallback float64) (float64, error) {
	if repository == nil {
		return fallback, nil
	}
	value, err := repository.GetByKey(ctx, key)
	if err != nil || value == nil {
		return fallback, nil
	}
	parsed, err := value.AsFloat()
	if err != nil {
		return 0, fmt.Errorf("seasonal year-end spike config: %w", err)
	}
	return parsed, nil
}
