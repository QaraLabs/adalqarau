package duplicateplancosts

import (
	"context"
	"fmt"
	"time"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	modelconfig "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

type Repository interface {
	ListDuplicate(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.DuplicatePlanCost, int64, error)
	ProcessDuplicate(context.Context, int32) (int32, error)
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

func (s *Service) List(ctx context.Context, filter indicatormodel.RiskListFilter) ([]indicatormodel.DuplicatePlanCost, int64, error) {
	return s.repository.ListDuplicate(ctx, filter)
}

func (s *Service) Process(ctx context.Context) (int32, *time.Time, error) {
	minimum := modelconfig.DefaultDuplicatePlanCostsMinDuplicateCount
	if s.configRepo != nil {
		value, err := s.configRepo.GetByKey(ctx, modelconfig.KeyDuplicatePlanCostsMinDuplicateCount)
		if err == nil && value != nil {
			parsed, parseErr := value.AsInt()
			if parseErr != nil {
				return 0, nil, fmt.Errorf("duplicate plan costs config: %w", parseErr)
			}
			minimum = int(parsed)
		}
	}
	count, err := s.repository.ProcessDuplicate(ctx, int32(minimum))
	if err != nil {
		return 0, nil, fmt.Errorf("process duplicate plan costs: %w", err)
	}
	updatedAt, err := s.LastUpdated(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("duplicate plan costs last updated: %w", err)
	}
	return count, updatedAt, nil
}

func (s *Service) LastUpdated(ctx context.Context) (*time.Time, error) {
	return s.repository.LastUpdated(ctx, indicatormodel.KeyDuplicatePlanCosts)
}
