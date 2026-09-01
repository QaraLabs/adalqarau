package roadmapsignals

import (
	"context"
	"fmt"
	"time"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	modelconfig "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

type Repository interface {
	ListRoadmapSignals(context.Context, string, indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapSignal, int64, error)
	ProcessDirectAwardConcentration(context.Context) (int32, error)
	ProcessRepeatedNeeds(context.Context) (int32, error)
	ProcessMultiSupplierFragmentation(context.Context, indicatormodel.MultiSupplierFragmentationProcessInput) (int32, error)
	ProcessPaymentWithoutAct(context.Context, indicatormodel.PaymentWithoutActProcessInput) (int32, error)
	ProcessSharedSupplierContacts(context.Context) (int32, error)
	ProcessAnomalousPrepayments(context.Context, indicatormodel.AnomalousPrepaymentProcessInput) (int32, error)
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

func (s *Service) List(ctx context.Context, indicator string, filter indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapSignal, int64, error) {
	return s.repository.ListRoadmapSignals(ctx, indicator, filter)
}

func (s *Service) Process(ctx context.Context, indicator string) (int32, *time.Time, error) {
	var count int32
	var err error
	switch indicator {
	case indicatormodel.KeyDirectAwardConcentration:
		count, err = s.repository.ProcessDirectAwardConcentration(ctx)
	case indicatormodel.KeyRepeatedNeed:
		count, err = s.repository.ProcessRepeatedNeeds(ctx)
	case indicatormodel.KeyMultiSupplierFragmentation:
		minSum, configErr := s.configFloat(ctx, modelconfig.KeyContractFragmentationMinSum, modelconfig.DefaultContractFragmentationMinSum)
		if configErr != nil {
			return 0, nil, configErr
		}
		maxSum, configErr := s.configFloat(ctx, modelconfig.KeyContractFragmentationMaxSum, modelconfig.DefaultContractFragmentationMaxSum)
		if configErr != nil {
			return 0, nil, configErr
		}
		count, err = s.repository.ProcessMultiSupplierFragmentation(ctx, indicatormodel.MultiSupplierFragmentationProcessInput{
			MinSum: minSum,
			MaxSum: maxSum,
		})
	case indicatormodel.KeyPaymentWithoutAct:
		count, err = s.repository.ProcessPaymentWithoutAct(ctx, indicatormodel.PaymentWithoutActProcessInput{
			MinCellContracts:     indicatormodel.PaymentWithoutActMinCellContracts,
			ActCoverageThreshold: indicatormodel.PaymentWithoutActCoverageThreshold,
			MinimumContractSum:   indicatormodel.PaymentWithoutActMinimumContractSum,
			EarlyPaymentDays:     indicatormodel.PaymentWithoutActEarlyPaymentDays,
			PaidShareThreshold:   indicatormodel.PaymentWithoutActPaidShareThreshold,
		})
	case indicatormodel.KeySharedSupplierContacts:
		count, err = s.repository.ProcessSharedSupplierContacts(ctx)
	case indicatormodel.KeyAnomalousPrepayment:
		count, err = s.repository.ProcessAnomalousPrepayments(ctx, indicatormodel.AnomalousPrepaymentProcessInput{
			MinGroupSize:           indicatormodel.AnomalousPrepaymentMinGroupSize,
			MinimumPrepayment:      indicatormodel.AnomalousPrepaymentMinimumPercentage,
			EarlyPaymentDays:       indicatormodel.AnomalousPrepaymentEarlyPaymentDays,
			MinimumRobustDeviation: indicatormodel.AnomalousPrepaymentMinimumRobustScore,
		})
	default:
		return 0, nil, fmt.Errorf("unsupported roadmap indicator %q", indicator)
	}
	if err != nil {
		return 0, nil, fmt.Errorf("process %s: %w", indicator, err)
	}
	updatedAt, err := s.LastUpdated(ctx, indicator)
	if err != nil {
		return 0, nil, fmt.Errorf("get %s last updated: %w", indicator, err)
	}
	return count, updatedAt, nil
}

func (s *Service) LastUpdated(ctx context.Context, indicator string) (*time.Time, error) {
	return s.repository.LastUpdated(ctx, indicator)
}

func (s *Service) configFloat(ctx context.Context, key string, fallback float64) (float64, error) {
	if s.configRepo == nil {
		return fallback, nil
	}
	value, err := s.configRepo.GetByKey(ctx, key)
	if err != nil || value == nil {
		return fallback, nil
	}
	parsed, err := value.AsFloat()
	if err != nil {
		return 0, fmt.Errorf("roadmap signals config: %w", err)
	}
	return parsed, nil
}
