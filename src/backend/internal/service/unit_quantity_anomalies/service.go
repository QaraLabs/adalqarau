package unitquantityanomalies

import (
	"context"
	"fmt"
	"time"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	modelconfig "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

type Repository interface {
	ListUnitQuantity(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.UnitQuantityAnomaly, int64, error)
	GetUnitQuantityComparison(context.Context, int64, int32, int32, []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error)
	ProcessUnitQuantity(context.Context, indicatormodel.UnitQuantityProcessInput) (int32, error)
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

func (s *Service) List(ctx context.Context, filter indicatormodel.RiskListFilter) ([]indicatormodel.UnitQuantityAnomaly, int64, error) {
	return s.repository.ListUnitQuantity(ctx, filter)
}

func (s *Service) GetComparison(ctx context.Context, anomalyID int64, page, limit int32, regionIDs []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error) {
	return s.repository.GetUnitQuantityComparison(ctx, anomalyID, page, limit, regionIDs)
}

func (s *Service) Process(ctx context.Context) (int32, *time.Time, error) {
	minGroupSize := modelconfig.DefaultUnitQuantityAnomalyMinGroupSize
	zscore := modelconfig.DefaultUnitQuantityAnomalyZscoreThreshold
	if s.configRepo != nil {
		if value, err := s.configRepo.GetByKey(ctx, modelconfig.KeyUnitQuantityAnomalyMinGroupSize); err == nil && value != nil {
			parsed, parseErr := value.AsInt()
			if parseErr != nil {
				return 0, nil, fmt.Errorf("unit quantity anomalies config: %w", parseErr)
			}
			minGroupSize = int(parsed)
		}
		if value, err := s.configRepo.GetByKey(ctx, modelconfig.KeyUnitQuantityAnomalyZscoreThreshold); err == nil && value != nil {
			parsed, parseErr := value.AsFloat()
			if parseErr != nil {
				return 0, nil, fmt.Errorf("unit quantity anomalies config: %w", parseErr)
			}
			zscore = parsed
		}
	}
	count, err := s.repository.ProcessUnitQuantity(ctx, indicatormodel.UnitQuantityProcessInput{
		MinGroupSize: int32(minGroupSize), ZscoreThreshold: zscore,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("process unit quantity anomalies: %w", err)
	}
	updatedAt, err := s.LastUpdated(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("unit quantity anomalies last updated: %w", err)
	}
	return count, updatedAt, nil
}

func (s *Service) LastUpdated(ctx context.Context) (*time.Time, error) {
	return s.repository.LastUpdated(ctx, indicatormodel.KeyUnitQuantityAnomalies)
}
