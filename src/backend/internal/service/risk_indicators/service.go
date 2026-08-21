package riskindicators

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	modelconfig "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/risk_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

const (
	IndicatorSeasonalYearEndSpike       = indicatormodel.KeySeasonalYearEndSpike
	IndicatorDuplicatePlanCosts         = indicatormodel.KeyDuplicatePlanCosts
	IndicatorUnitQuantityAnomalies      = indicatormodel.KeyUnitQuantityAnomalies
	IndicatorDirectAwardConcentration   = indicatormodel.KeyDirectAwardConcentration
	IndicatorRepeatedNeed               = indicatormodel.KeyRepeatedNeed
	IndicatorMultiSupplierFragmentation = indicatormodel.KeyMultiSupplierFragmentation
	IndicatorPaymentWithoutAct          = indicatormodel.KeyPaymentWithoutAct
	IndicatorSharedSupplierContacts     = indicatormodel.KeySharedSupplierContacts
	IndicatorAnomalousPrepayment        = indicatormodel.KeyAnomalousPrepayment

	seasonalBusinessTimezone = "Asia/Almaty"
	seasonalMinPaymentDate   = "2000-01-01"
)

var errMissingQueries = errors.New("risk_indicators.Service: database queries are not configured")

type ConfigRepository interface {
	GetByKey(ctx context.Context, key string) (*modelconfig.ServiceConfig, error)
}

type Repository interface {
	CanAccess(context.Context, []int32, string) (bool, error)
	CheckAccessFlags(context.Context, []int32) ([]indicatormodel.AccessFlag, error)
	ListYears(context.Context, string) ([]int32, error)
	ListTradeMethods(context.Context, string) ([]string, error)
	ListSeasonal(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error)
	ListDuplicate(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.DuplicatePlanCost, int64, error)
	ListUnitQuantity(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.UnitQuantityAnomaly, int64, error)
	ListRoadmapSignals(context.Context, string, indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapSignal, int64, error)
	GetUnitQuantityComparison(context.Context, int64, int32, int32, []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error)
	ProcessSeasonal(context.Context, indicatormodel.SeasonalProcessInput) (int32, error)
	ProcessDuplicate(context.Context, int32) (int32, error)
	ProcessUnitQuantity(context.Context, indicatormodel.UnitQuantityProcessInput) (int32, error)
	ProcessDirectAwardConcentration(context.Context) (int32, error)
	ProcessRepeatedNeeds(context.Context) (int32, error)
	ProcessMultiSupplierFragmentation(context.Context, indicatormodel.MultiSupplierFragmentationProcessInput) (int32, error)
	ProcessPaymentWithoutAct(context.Context, indicatormodel.PaymentWithoutActProcessInput) (int32, error)
	ProcessSharedSupplierContacts(context.Context) (int32, error)
	ProcessAnomalousPrepayments(context.Context, indicatormodel.AnomalousPrepaymentProcessInput) (int32, error)
	LastUpdated(context.Context, string) (*time.Time, error)
}

type indicatorCacheInvalidator interface {
	InvalidateIndicator(ctx context.Context, indicator string)
}

type homeSummaryInvalidator interface {
	InvalidateIndicatorSummaries()
}

type Option func(*Service)

func WithIndicatorCacheInvalidator(invalidator indicatorCacheInvalidator) Option {
	return func(service *Service) {
		service.indicatorCache = invalidator
	}
}

func WithHomeSummaryInvalidator(invalidator homeSummaryInvalidator) Option {
	return func(service *Service) {
		service.homeSummary = invalidator
	}
}

type Service struct {
	repository     Repository
	configRepo     ConfigRepository
	indicatorCache indicatorCacheInvalidator
	homeSummary    homeSummaryInvalidator
}

type ProcessResult struct {
	Indicator      string
	ProcessedCount int32
	LastUpdated    *timestamppb.Timestamp
}

func NewService(repository Repository, configRepo ConfigRepository, options ...Option) *Service {
	service := &Service{
		repository: repository,
		configRepo: configRepo,
	}
	for _, option := range options {
		option(service)
	}
	return service
}

func (s *Service) AccessibleIndicators(ctx context.Context) (map[string]bool, error) {
	const op = "risk_indicators.Service.AccessibleIndicators"
	if s.repository == nil {
		return nil, errMissingQueries
	}
	roles, err := rolesFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if !roles.IsAdmin() {
		return map[string]bool{}, nil
	}
	rows, err := s.repository.CheckAccessFlags(ctx, roleIDs(roles))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	accessible := make(map[string]bool, len(rows))
	for _, row := range rows {
		accessible[row.Indicator] = row.Accessible
	}
	return accessible, nil
}

func (s *Service) ListIndicatorAccessFlags(ctx context.Context) ([]*pb.IndicatorAccessFlag, error) {
	const op = "risk_indicators.Service.ListIndicatorAccessFlags"
	if s.repository == nil {
		return nil, errMissingQueries
	}
	roles, err := rolesFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	rows, err := s.repository.CheckAccessFlags(ctx, roleIDs(roles))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	flags := make([]*pb.IndicatorAccessFlag, 0, len(rows))
	for _, row := range rows {
		flags = append(flags, riskAccessFlagToProto(row))
	}
	return flags, nil
}

func (s *Service) ListSeasonalYearEndSpikeYears(ctx context.Context) ([]int32, error) {
	if err := s.ensureIndicatorAccess(ctx, IndicatorSeasonalYearEndSpike); err != nil {
		return nil, err
	}
	return s.repository.ListYears(ctx, IndicatorSeasonalYearEndSpike)
}
func (s *Service) ListDuplicatePlanCostYears(ctx context.Context) ([]int32, error) {
	if err := s.ensureIndicatorAccess(ctx, IndicatorDuplicatePlanCosts); err != nil {
		return nil, err
	}
	return s.repository.ListYears(ctx, IndicatorDuplicatePlanCosts)
}
func (s *Service) ListUnitQuantityAnomalyYears(ctx context.Context) ([]int32, error) {
	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return nil, err
	}
	return s.repository.ListYears(ctx, IndicatorUnitQuantityAnomalies)
}

func (s *Service) ListRoadmapSignalYears(ctx context.Context, indicator string) ([]int32, error) {
	if !isRoadmapIndicator(indicator) {
		return nil, human_error.BadRequest(nil, "Недопустимый индикатор")
	}
	if err := s.ensureIndicatorAccess(ctx, indicator); err != nil {
		return nil, err
	}
	return s.repository.ListYears(ctx, indicator)
}

func (s *Service) ListTradeMethods(ctx context.Context, indicator string) ([]string, error) {
	if err := s.ensureIndicatorAccess(ctx, indicator); err != nil {
		return nil, err
	}
	return s.repository.ListTradeMethods(ctx, indicator)
}

func (s *Service) ListRoadmapSignals(
	ctx context.Context,
	indicator string,
	filter ListFilter,
) ([]*pb.RoadmapSignal, int, error) {
	const op = "risk_indicators.Service.ListRoadmapSignals"
	if !isRoadmapIndicator(indicator) {
		return nil, 0, human_error.BadRequest(nil, "Недопустимый индикатор")
	}
	if err := s.ensureIndicatorAccess(ctx, indicator); err != nil {
		return nil, 0, err
	}
	rows, count, err := s.repository.ListRoadmapSignals(
		ctx,
		indicator,
		repositoryFilter(filter, map[string]string{
			"ID": "ID", "YEAR": "YEAR", "REGION": "REGION", "AMOUNT": "AMOUNT",
			"SHARE": "SHARE", "COUNT": "COUNT",
		}),
	)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	items := make([]*pb.RoadmapSignal, 0, len(rows))
	for _, row := range rows {
		items = append(items, roadmapSignalToProto(row))
	}
	return items, int(count), nil
}

func isRoadmapIndicator(indicator string) bool {
	switch indicator {
	case indicatormodel.KeyDirectAwardConcentration,
		indicatormodel.KeyRepeatedNeed,
		indicatormodel.KeyMultiSupplierFragmentation,
		indicatormodel.KeyPaymentWithoutAct,
		indicatormodel.KeySharedSupplierContacts,
		indicatormodel.KeyAnomalousPrepayment:
		return true
	default:
		return false
	}
}

func (s *Service) ListSeasonalYearEndSpikes(ctx context.Context, filter ListFilter) ([]*pb.SeasonalYearEndSpike, int, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ListSeasonalYearEndSpikes"
	if err := s.ensureIndicatorAccess(ctx, IndicatorSeasonalYearEndSpike); err != nil {
		return nil, 0, nil, err
	}
	rows, count, err := s.repository.ListSeasonal(ctx, repositoryFilter(filter, map[string]string{"ID": "ID", "SPIKE_MONTH": "SPIKE_MONTH", "SPIKE_MONTH_SUM": "SPIKE_MONTH_SUM", "AVERAGE_MONTH_SUM": "AVERAGE_MONTH_SUM", "SPIKE_RATIO": "SPIKE_RATIO", "CONTRACT_COUNT": "CONTRACT_COUNT", "YEAR": "YEAR", "REGION": "REGION"}))
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	items := make([]*pb.SeasonalYearEndSpike, 0, len(rows))
	for _, row := range rows {
		items = append(items, seasonalYearEndSpikeToProto(row))
	}
	lastUpdated, err := s.GetSeasonalYearEndSpikeLastUpdated(ctx)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return items, int(count), timeToProto(lastUpdated), nil
}

func (s *Service) ListDuplicatePlanCosts(ctx context.Context, filter ListFilter) ([]*pb.DuplicatePlanCost, int, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ListDuplicatePlanCosts"
	if err := s.ensureIndicatorAccess(ctx, IndicatorDuplicatePlanCosts); err != nil {
		return nil, 0, nil, err
	}
	rows, count, err := s.repository.ListDuplicate(ctx, repositoryFilter(filter, map[string]string{"ID": "ID", "REF_ENSTRU_CODE": "REF_ENSTRU_CODE", "DUPLICATE_PRICE": "DUPLICATE_PRICE", "DUPLICATE_COUNT": "DUPLICATE_COUNT", "DUPLICATE_SUM": "DUPLICATE_SUM", "YEAR": "YEAR", "REGION": "REGION"}))
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	items := make([]*pb.DuplicatePlanCost, 0, len(rows))
	for _, row := range rows {
		items = append(items, duplicatePlanCostToProto(row))
	}
	lastUpdated, err := s.GetDuplicatePlanCostsLastUpdated(ctx)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return items, int(count), timeToProto(lastUpdated), nil
}

func (s *Service) ListUnitQuantityAnomalies(ctx context.Context, filter ListFilter) ([]*pb.UnitQuantityAnomaly, int, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ListUnitQuantityAnomalies"
	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return nil, 0, nil, err
	}
	rows, count, err := s.repository.ListUnitQuantity(ctx, repositoryFilter(filter, map[string]string{"ID": "ID", "REF_ENSTRU_CODE": "REF_ENSTRU_CODE", "QUANTITY": "QUANTITY", "UNIT_PRICE": "UNIT_PRICE", "GROUP_AVG_UNIT_PRICE": "GROUP_AVG_UNIT_PRICE", "ZSCORE": "ZSCORE", "GROUP_SIZE": "GROUP_SIZE", "YEAR": "YEAR", "REGION": "REGION"}))
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	items := make([]*pb.UnitQuantityAnomaly, 0, len(rows))
	for _, row := range rows {
		items = append(items, unitQuantityAnomalyToProto(row))
	}
	lastUpdated, err := s.GetUnitQuantityAnomaliesLastUpdated(ctx)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return items, int(count), timeToProto(lastUpdated), nil
}

func (s *Service) GetUnitQuantityAnomalyComparison(ctx context.Context, anomalyID int64, page, limit int32, regionIDs []int32) (*pb.UnitQuantityAnomaly, []*pb.UnitQuantityComparisonPosition, int, error) {
	const op = "risk_indicators.Service.GetUnitQuantityAnomalyComparison"
	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return nil, nil, 0, err
	}
	anomaly, rows, total, err := s.repository.GetUnitQuantityComparison(ctx, anomalyID, page, limit, regionIDs)
	if err != nil {
		if errors.Is(err, indicatormodel.ErrRiskIndicatorNotFound) {
			return nil, nil, 0, human_error.NotFound(err, "Аномалия не найдена")
		}
		return nil, nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	positions := make([]*pb.UnitQuantityComparisonPosition, 0, len(rows))
	for _, item := range rows {
		name := item.RefEnstruName
		positions = append(positions, &pb.UnitQuantityComparisonPosition{ContractId: item.ContractID, ContractPlanId: item.ContractPlanID, Customer: companyIdentityToCustomer(item.Customer), Supplier: companyIdentityToSupplier(item.Supplier), RegionId: item.RegionID, Year: item.Year, RefEnstruCode: item.RefEnstruCode, RefEnstruName: &name, RefUnitsCode: item.RefUnitsCode, Quantity: item.Quantity, Amount: item.Amount, UnitPrice: item.UnitPrice, Suspicious: item.Suspicious})
	}
	return unitQuantityAnomalyToProto(anomaly), positions, int(total), nil
}

func (s *Service) ProcessSeasonalYearEndSpikes(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ProcessSeasonalYearEndSpikes"

	if err := s.ensureIndicatorAccess(ctx, IndicatorSeasonalYearEndSpike); err != nil {
		return 0, nil, err
	}

	count, lastUpdated, err := s.processSeasonalYearEndSpikes(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	return count, lastUpdated, nil
}

func (s *Service) ProcessDuplicatePlanCosts(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ProcessDuplicatePlanCosts"

	if err := s.ensureIndicatorAccess(ctx, IndicatorDuplicatePlanCosts); err != nil {
		return 0, nil, err
	}

	count, lastUpdated, err := s.processDuplicatePlanCosts(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	return count, lastUpdated, nil
}

func (s *Service) ProcessUnitQuantityAnomalies(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ProcessUnitQuantityAnomalies"

	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return 0, nil, err
	}

	count, lastUpdated, err := s.processUnitQuantityAnomalies(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	return count, lastUpdated, nil
}

func (s *Service) ProcessActiveIndicators(ctx context.Context) ([]ProcessResult, error) {
	const op = "risk_indicators.Service.ProcessActiveIndicators"

	if s.repository == nil {
		return nil, errMissingQueries
	}

	processors := []struct {
		indicator string
		process   func(context.Context) (int32, *timestamppb.Timestamp, error)
	}{
		{
			indicator: IndicatorSeasonalYearEndSpike,
			process:   s.processSeasonalYearEndSpikes,
		},
		{
			indicator: IndicatorDuplicatePlanCosts,
			process:   s.processDuplicatePlanCosts,
		},
		{
			indicator: IndicatorUnitQuantityAnomalies,
			process:   s.processUnitQuantityAnomalies,
		},
		{
			indicator: indicatormodel.DirectAwardConcentration,
			process:   s.processDirectAwardConcentration,
		},
		{
			indicator: indicatormodel.RepeatedNeed,
			process:   s.processRepeatedNeeds,
		},
		{
			indicator: indicatormodel.MultiSupplierFragmentation,
			process:   s.processMultiSupplierFragmentation,
		},
		{
			indicator: indicatormodel.PaymentWithoutAct,
			process:   s.processPaymentWithoutAct,
		},
		{
			indicator: indicatormodel.SharedSupplierContacts,
			process:   s.processSharedSupplierContacts,
		},
		{
			indicator: indicatormodel.AnomalousPrepayment,
			process:   s.processAnomalousPrepayments,
		},
	}

	results := make([]ProcessResult, 0, len(processors))
	for _, processor := range processors {
		count, lastUpdated, err := processor.process(ctx)
		if err != nil {
			return nil, fmt.Errorf("%s: process %s: %w", op, processor.indicator, err)
		}
		results = append(results, ProcessResult{
			Indicator:      processor.indicator,
			ProcessedCount: count,
			LastUpdated:    lastUpdated,
		})
	}

	return results, nil
}

func (s *Service) processSeasonalYearEndSpikes(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.processSeasonalYearEndSpikes"
	minPaymentDate, asOfExclusive, err := seasonalPaymentWindow(time.Now())
	if err != nil {
		return 0, nil, fmt.Errorf("%s: payment window: %w", op, err)
	}
	count, err := s.repository.ProcessSeasonal(ctx, indicatormodel.SeasonalProcessInput{BusinessTimezone: seasonalBusinessTimezone, MinPaymentDate: minPaymentDate, AsOfExclusive: asOfExclusive, MinTotalSum: s.configFloat(ctx, modelconfig.KeySeasonalYearEndMinTotalSum, modelconfig.DefaultSeasonalYearEndMinTotalSum), MinPaymentCount: int32(s.configInt(ctx, modelconfig.KeySeasonalYearEndMinPaymentCount, modelconfig.DefaultSeasonalYearEndMinPaymentCount)), DecemberShareThreshold: s.configFloat(ctx, modelconfig.KeySeasonalYearEndDecemberShareThreshold, modelconfig.DefaultSeasonalYearEndDecemberShareThreshold)})
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	lastUpdated, err := s.GetSeasonalYearEndSpikeLastUpdated(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return count, timeToProto(lastUpdated), nil
}

func seasonalPaymentWindow(now time.Time) (time.Time, time.Time, error) {
	location, err := time.LoadLocation(seasonalBusinessTimezone)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("load business timezone: %w", err)
	}
	minPaymentDate, err := time.Parse(time.DateOnly, seasonalMinPaymentDate)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("parse minimum payment date: %w", err)
	}
	businessDate := now.In(location)
	asOfExclusive := time.Date(businessDate.Year(), businessDate.Month(), businessDate.Day()+1, 0, 0, 0, 0, location)
	return minPaymentDate, asOfExclusive, nil
}

func (s *Service) processDuplicatePlanCosts(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	count, err := s.repository.ProcessDuplicate(ctx, int32(s.configInt(ctx, modelconfig.KeyDuplicatePlanCostsMinDuplicateCount, modelconfig.DefaultDuplicatePlanCostsMinDuplicateCount)))
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processDuplicatePlanCosts: %w", err)
	}
	lastUpdated, err := s.GetDuplicatePlanCostsLastUpdated(ctx)
	if err != nil {
		return 0, nil, err
	}
	return count, timeToProto(lastUpdated), nil
}

func (s *Service) processUnitQuantityAnomalies(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	count, err := s.repository.ProcessUnitQuantity(ctx, indicatormodel.UnitQuantityProcessInput{MinGroupSize: int32(s.configInt(ctx, modelconfig.KeyUnitQuantityAnomalyMinGroupSize, modelconfig.DefaultUnitQuantityAnomalyMinGroupSize)), ZscoreThreshold: s.configFloat(ctx, modelconfig.KeyUnitQuantityAnomalyZscoreThreshold, modelconfig.DefaultUnitQuantityAnomalyZscoreThreshold)})
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processUnitQuantityAnomalies: %w", err)
	}
	lastUpdated, err := s.GetUnitQuantityAnomaliesLastUpdated(ctx)
	if err != nil {
		return 0, nil, err
	}
	return count, timeToProto(lastUpdated), nil
}

func (s *Service) processDirectAwardConcentration(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	count, err := s.repository.ProcessDirectAwardConcentration(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processDirectAwardConcentration: %w", err)
	}
	lastUpdated, err := s.repository.LastUpdated(ctx, indicatormodel.KeyDirectAwardConcentration)
	if err != nil {
		return 0, nil, err
	}
	return count, timeToProto(lastUpdated), nil
}

func (s *Service) processRepeatedNeeds(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	count, err := s.repository.ProcessRepeatedNeeds(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processRepeatedNeeds: %w", err)
	}
	lastUpdated, err := s.repository.LastUpdated(ctx, indicatormodel.KeyRepeatedNeed)
	if err != nil {
		return 0, nil, err
	}
	return count, timeToProto(lastUpdated), nil
}

func (s *Service) processMultiSupplierFragmentation(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	input := indicatormodel.MultiSupplierFragmentationProcessInput{
		MinSum: s.configFloat(ctx, modelconfig.KeyContractFragmentationMinSum, modelconfig.DefaultContractFragmentationMinSum),
		MaxSum: s.configFloat(ctx, modelconfig.KeyContractFragmentationMaxSum, modelconfig.DefaultContractFragmentationMaxSum),
	}
	count, err := s.repository.ProcessMultiSupplierFragmentation(ctx, input)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processMultiSupplierFragmentation: %w", err)
	}
	lastUpdated, err := s.repository.LastUpdated(ctx, indicatormodel.KeyMultiSupplierFragmentation)
	if err != nil {
		return 0, nil, err
	}
	return count, timeToProto(lastUpdated), nil
}

func (s *Service) processPaymentWithoutAct(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	count, err := s.repository.ProcessPaymentWithoutAct(ctx, indicatormodel.PaymentWithoutActProcessInput{
		MinCellContracts:     indicatormodel.PaymentWithoutActMinCellContracts,
		ActCoverageThreshold: indicatormodel.PaymentWithoutActCoverageThreshold,
		MinimumContractSum:   indicatormodel.PaymentWithoutActMinimumContractSum,
		EarlyPaymentDays:     indicatormodel.PaymentWithoutActEarlyPaymentDays,
		PaidShareThreshold:   indicatormodel.PaymentWithoutActPaidShareThreshold,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processPaymentWithoutAct: %w", err)
	}
	lastUpdated, err := s.repository.LastUpdated(ctx, indicatormodel.KeyPaymentWithoutAct)
	if err != nil {
		return 0, nil, err
	}
	return count, timeToProto(lastUpdated), nil
}

func (s *Service) processSharedSupplierContacts(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	count, err := s.repository.ProcessSharedSupplierContacts(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processSharedSupplierContacts: %w", err)
	}
	lastUpdated, err := s.repository.LastUpdated(ctx, indicatormodel.KeySharedSupplierContacts)
	if err != nil {
		return 0, nil, err
	}
	return count, timeToProto(lastUpdated), nil
}

func (s *Service) processAnomalousPrepayments(ctx context.Context) (int32, *timestamppb.Timestamp, error) {
	count, err := s.repository.ProcessAnomalousPrepayments(ctx, indicatormodel.AnomalousPrepaymentProcessInput{
		MinGroupSize:           indicatormodel.AnomalousPrepaymentMinGroupSize,
		MinimumPrepayment:      indicatormodel.AnomalousPrepaymentMinimumPercentage,
		EarlyPaymentDays:       indicatormodel.AnomalousPrepaymentEarlyPaymentDays,
		MinimumRobustDeviation: indicatormodel.AnomalousPrepaymentMinimumRobustScore,
	})
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processAnomalousPrepayments: %w", err)
	}
	lastUpdated, err := s.repository.LastUpdated(ctx, indicatormodel.KeyAnomalousPrepayment)
	if err != nil {
		return 0, nil, err
	}
	return count, timeToProto(lastUpdated), nil
}

func (s *Service) GetSeasonalYearEndSpikeLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.repository.LastUpdated(ctx, IndicatorSeasonalYearEndSpike)
}

func (s *Service) GetDuplicatePlanCostsLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.repository.LastUpdated(ctx, IndicatorDuplicatePlanCosts)
}

func (s *Service) GetUnitQuantityAnomaliesLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.repository.LastUpdated(ctx, IndicatorUnitQuantityAnomalies)
}

func (s *Service) ensureIndicatorAccess(ctx context.Context, indicator string) error {
	const op = "risk_indicators.Service.ensureIndicatorAccess"
	for _, definition := range indicatormodel.Catalog() {
		if definition.JobName == indicator && definition.Access == indicatormodel.AccessPublic {
			return nil
		}
	}

	roles, err := rolesFromContext(ctx)
	if err != nil {
		return err
	}
	if !roles.IsAdmin() {
		return human_error.AccessDenied(
			fmt.Errorf("%s: indicator %s requires admin role", op, indicator),
			human_error.MsgAccessDeniedAdminRequired,
		)
	}

	if s.repository == nil {
		return errMissingQueries
	}

	allowed, err := s.repository.CanAccess(ctx, roleIDs(roles), indicator)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if !allowed {
		return human_error.AccessDenied(
			fmt.Errorf("%s: indicator %s access denied", op, indicator),
			"Индикатор отключен или недоступен для вашей роли",
		)
	}

	return nil
}

func (s *Service) configInt(ctx context.Context, key string, defaultValue int) int {
	if s.configRepo == nil {
		return defaultValue
	}
	cfg, err := s.configRepo.GetByKey(ctx, key)
	if err != nil || cfg == nil {
		return defaultValue
	}
	return int(cfg.AsInt())
}

func (s *Service) configFloat(ctx context.Context, key string, defaultValue float64) float64 {
	if s.configRepo == nil {
		return defaultValue
	}
	cfg, err := s.configRepo.GetByKey(ctx, key)
	if err != nil || cfg == nil {
		return defaultValue
	}
	return cfg.AsFloat()
}

type ListFilter struct {
	Page           int32
	Limit          int32
	Year           int32
	Years          []int32
	Months         []int32
	TradeMethods   []string
	Status         int32
	RegionIDs      []int32
	CustomerSearch string
	CustomerBIN    string
	SupplierSearch string
	SupplierBIN    string
	IDSearch       string
	ContractID     string
	TenderID       string
	TruCode        string
	SortField      string
	SortAsc        bool
	HasSort        bool
}

func (f ListFilter) Offset() int32 {
	return (f.Page - 1) * f.Limit
}

func selectListSort(filter ListFilter, supportedFields map[string]string) (*string, *bool) {
	if !filter.HasSort {
		return nil, nil
	}
	field, ok := supportedFields[filter.SortField]
	if !ok {
		return nil, nil
	}
	return &field, &filter.SortAsc
}

func repositoryFilter(filter ListFilter, supported map[string]string) indicatormodel.RiskListFilter {
	sortField, sortAsc := selectListSort(filter, supported)
	return indicatormodel.RiskListFilter{Year: yearPtr(filter.Year), Years: filter.Years, Months: filter.Months, TradeMethods: filter.TradeMethods, RegionIDs: filter.RegionIDs, TruCode: lo.EmptyableToPtr(filter.TruCode), CustomerSearch: lo.EmptyableToPtr(filter.CustomerSearch), CustomerBIN: lo.EmptyableToPtr(filter.CustomerBIN), SupplierSearch: lo.EmptyableToPtr(filter.SupplierSearch), SupplierBIN: lo.EmptyableToPtr(filter.SupplierBIN), IDSearch: lo.EmptyableToPtr(filter.IDSearch), IDSearchID: parseIDSearch(filter.IDSearch), ContractID: lo.EmptyableToPtr(filter.ContractID), TenderID: lo.EmptyableToPtr(filter.TenderID), SortField: sortField, SortAsc: sortAsc, Offset: filter.Offset(), Limit: filter.Limit}
}

func companyIdentityToCustomer(value indicatormodel.CompanyIdentity) *pbshared.Customer {
	return customer(value.BIN, value.Name, value.FullName, value.NameKK, value.FullNameKK)
}
func companyIdentityToSupplier(value indicatormodel.CompanyIdentity) *pbshared.Supplier {
	return supplier(value.BIN, value.Name, value.FullName, value.NameKK, value.FullNameKK)
}

func roadmapSignalToProto(value indicatormodel.RoadmapSignal) *pb.RoadmapSignal {
	suppliers := make([]*pbshared.Supplier, 0, len(value.Suppliers))
	for _, item := range value.Suppliers {
		suppliers = append(suppliers, companyIdentityToSupplier(item))
	}
	result := &pb.RoadmapSignal{
		Indicator:       value.Indicator,
		Id:              value.ID,
		Suppliers:       suppliers,
		Year:            value.Year,
		RegionId:        value.RegionID,
		ContractIds:     value.ContractIDs,
		ContractPlanIds: value.ContractPlanIDs,
		RefEnstruCode:   value.RefEnstruCode,
		RefEnstruName:   value.RefEnstruName,
		RefUnitsCode:    value.RefUnitsCode,
		AmountMetrics:   value.AmountMetrics,
		ShareMetrics:    value.ShareMetrics,
		CountMetrics:    value.CountMetrics,
		Evidence:        roadmapEvidence(value),
	}
	if value.Customer != nil {
		result.Customer = companyIdentityToCustomer(*value.Customer)
	}
	return result
}

func roadmapEvidence(value indicatormodel.RoadmapSignal) string {
	switch value.Indicator {
	case indicatormodel.KeyDirectAwardConcentration:
		return fmt.Sprintf(
			"Доля поставщика %.1f%%; его договоров: %d; прямых договоров категории: %d",
			value.ShareMetrics["supplier_share"]*100,
			value.CountMetrics["supplier_contract_count"],
			value.CountMetrics["direct_contract_count"],
		)
	case indicatormodel.KeyRepeatedNeed:
		return fmt.Sprintf(
			"Точное повторение оплаченной потребности: %d договоров у %d поставщиков",
			value.CountMetrics["contract_count"],
			value.CountMetrics["supplier_count"],
		)
	case indicatormodel.KeyMultiSupplierFragmentation:
		return fmt.Sprintf(
			"Закупка раздроблена на %d договоров между %d поставщиками",
			value.CountMetrics["contract_count"],
			value.CountMetrics["supplier_count"],
		)
	case indicatormodel.KeyPaymentWithoutAct:
		return fmt.Sprintf(
			"Оплачено %.1f%% суммы договора при покрытии актами %.1f%%",
			value.ShareMetrics["paid_share"]*100,
			value.ShareMetrics["act_coverage"]*100,
		)
	case indicatormodel.KeySharedSupplierContacts:
		return fmt.Sprintf(
			"Общий контакт обнаружен у %d поставщиков",
			value.CountMetrics["supplier_count"],
		)
	case indicatormodel.KeyAnomalousPrepayment:
		return fmt.Sprintf(
			"Предоплата %.1f%% при медиане группы %.1f%%",
			value.ShareMetrics["prepayment_percentage"],
			value.ShareMetrics["group_median_prepayment"],
		)
	default:
		return "Обнаружен риск-индикатор"
	}
}

type seasonalPaymentEvidence struct {
	Sum  float64 `json:"sum"`
	Date string  `json:"date"`
}

type seasonalContractEvidence struct {
	ContractID        int64                     `json:"contract_id"`
	ContractNumberSys string                    `json:"contract_number_sys"`
	PaymentSum        float64                   `json:"payment_sum"`
	Payments          []seasonalPaymentEvidence `json:"payments"`
	PlanSum           float64                   `json:"plan_sum"`
	PlanCreatedAt     string                    `json:"plan_created_at"`
	Description       string                    `json:"normalized_description"`
}

type planEvidence struct {
	ContractID            int64    `json:"contract_id"`
	ContractPlanID        int64    `json:"contract_plan_id"`
	RefEnstruCode         string   `json:"ref_enstru_code"`
	RefEnstruName         *string  `json:"ref_enstru_name"`
	RefUnitsCode          string   `json:"ref_units_code"`
	PlanQuantity          float64  `json:"plan_quantity"`
	PlanPrice             float64  `json:"plan_price"`
	PlanSum               float64  `json:"plan_sum"`
	Prepayment            *float64 `json:"prepayment"`
	PlanCreatedAt         string   `json:"plan_created_at"`
	NormalizedDescription string   `json:"normalized_description"`
	NormalizedPrice       float64  `json:"normalized_price"`
	NormalizedQuantity    float64  `json:"normalized_quantity"`
	Price                 float64  `json:"price"`
	Count                 float64  `json:"count"`
}

func rolesFromContext(ctx context.Context) (auth.UserRoles, error) {
	roles, ok := context_info.GetRoles(ctx)
	if !ok {
		return nil, human_error.AccessDenied(
			fmt.Errorf("risk_indicators: roles not found"),
			human_error.MsgAccessDeniedAuthenticationRequired,
		)
	}
	return roles, nil
}

func roleIDs(roles auth.UserRoles) []int32 {
	ids := make([]int32, 0, len(roles))
	for _, role := range roles {
		ids = append(ids, int32(role))
	}
	return ids
}

func yearPtr(year int32) *int32 {
	if year == 0 {
		return nil
	}
	return &year
}

func parseIDSearch(value string) *int64 {
	if value == "" {
		return nil
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil
	}
	return &id
}

func riskAccessFlagToProto(flag indicatormodel.AccessFlag) *pb.IndicatorAccessFlag {
	return &pb.IndicatorAccessFlag{Indicator: indicatorToProto(flag.Indicator), Enabled: flag.Enabled, AllowedRoles: roleIDsToProto(flag.AllowedRoleIDs), Accessible: flag.Accessible, Description: flag.Description, UpdatedAt: timeToProto(flag.UpdatedAt)}
}

func indicatorToProto(indicator string) pbshared.SortIndicator {
	switch indicator {
	case IndicatorSeasonalYearEndSpike:
		return pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
	case IndicatorDuplicatePlanCosts:
		return pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS
	case IndicatorUnitQuantityAnomalies:
		return pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES
	case indicatormodel.KeyDirectAwardConcentration:
		return pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION
	case indicatormodel.KeyRepeatedNeed:
		return pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED
	case indicatormodel.KeyMultiSupplierFragmentation:
		return pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION
	case indicatormodel.KeyPaymentWithoutAct:
		return pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT
	case indicatormodel.KeySharedSupplierContacts:
		return pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS
	case indicatormodel.KeyAnomalousPrepayment:
		return pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT
	default:
		return pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED
	}
}

func roleIDsToProto(roleIDs []int32) []pbshared.UserRole {
	roles := make([]pbshared.UserRole, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		switch auth.UserRole(roleID) {
		case auth.UserRoleUser:
			roles = append(roles, pbshared.UserRole_USER_ROLE_USER)
		case auth.UserRoleAdmin:
			roles = append(roles, pbshared.UserRole_USER_ROLE_ADMIN)
		case auth.UserRoleViewer:
			roles = append(roles, pbshared.UserRole_USER_ROLE_VIEWER)
		default:
			roles = append(roles, pbshared.UserRole_USER_ROLE_UNSPECIFIED)
		}
	}
	return roles
}

func seasonalYearEndSpikeToProto(row indicatormodel.SeasonalYearEndSpikeRecord) *pb.SeasonalYearEndSpike {
	return &pb.SeasonalYearEndSpike{
		Id: row.ID,
		Customer: customer(
			row.Customer.BIN,
			row.Customer.Name,
			row.Customer.FullName,
			row.Customer.NameKK,
			row.Customer.FullNameKK,
		),
		Supplier: supplier(
			row.Supplier.BIN,
			row.Supplier.Name,
			row.Supplier.FullName,
			row.Supplier.NameKK,
			row.Supplier.FullNameKK,
		),
		RegionId:        row.RegionID,
		Year:            row.Year,
		SpikeMonth:      12,
		SpikeMonthSum:   row.DecemberSum,
		AverageMonthSum: averageNonSpikeMonth(row.TotalSum, row.DecemberSum),
		SpikeRatio:      row.DecemberShare,
		YearTotalSum:    row.TotalSum,
		ContractCount:   row.ContractCount,
		PlanEvidence:    nil,
		Contracts:       seasonalContracts(row.Evidence),
	}
}

func duplicatePlanCostToProto(row indicatormodel.DuplicatePlanCost) *pb.DuplicatePlanCost {
	return &pb.DuplicatePlanCost{
		Id: row.ID,
		Customer: customer(
			row.Customer.BIN,
			row.Customer.Name,
			row.Customer.FullName,
			row.Customer.NameKK,
			row.Customer.FullNameKK,
		),
		Supplier: supplier(
			row.Supplier.BIN,
			row.Supplier.Name,
			row.Supplier.FullName,
			row.Supplier.NameKK,
			row.Supplier.FullNameKK,
		),
		RegionId:       row.RegionID,
		Year:           row.Year,
		RefEnstruCode:  row.RefEnstruCode,
		RefEnstruName:  row.RefEnstruName,
		RefUnitsCode:   row.RefUnitsCode,
		DuplicatePrice: duplicatePrice(row.DuplicateSum, row.DuplicateCount),
		DuplicateCount: row.DuplicateCount,
		DuplicateSum:   row.DuplicateSum,
		PlanEvidence:   evidenceList(row.Evidence),
	}
}

func unitQuantityAnomalyToProto(row indicatormodel.UnitQuantityAnomaly) *pb.UnitQuantityAnomaly {
	return &pb.UnitQuantityAnomaly{
		Id: row.ID,
		Customer: customer(
			row.Customer.BIN,
			row.Customer.Name,
			row.Customer.FullName,
			row.Customer.NameKK,
			row.Customer.FullNameKK,
		),
		Supplier: supplier(
			row.Supplier.BIN,
			row.Supplier.Name,
			row.Supplier.FullName,
			row.Supplier.NameKK,
			row.Supplier.FullNameKK,
		),
		RegionId:             row.RegionID,
		Year:                 row.Year,
		RefEnstruCode:        row.RefEnstruCode,
		RefEnstruName:        row.RefEnstruName,
		RefUnitsCode:         row.RefUnitsCode,
		PlanEvidence:         firstEvidence(row.Evidence),
		Quantity:             row.Quantity,
		Amount:               row.Amount,
		UnitPrice:            row.UnitPrice,
		GroupAvgUnitPrice:    row.GroupAvgUnitPrice,
		GroupStddevUnitPrice: row.GroupStddevUnitPrice,
		Zscore:               row.Zscore,
		GroupSize:            row.GroupSize,
	}
}

func customer(bin, name, fullName, nameKK, fullNameKK string) *pbshared.Customer {
	return &pbshared.Customer{
		Bin:        bin,
		Name:       name,
		FullName:   fullName,
		NameKk:     nameKK,
		FullNameKk: fullNameKK,
	}
}

func supplier(bin, name, fullName, nameKK, fullNameKK string) *pbshared.Supplier {
	return &pbshared.Supplier{
		Bin:        bin,
		Name:       name,
		FullName:   fullName,
		NameKk:     nameKK,
		FullNameKk: fullNameKK,
	}
}

func seasonalContracts(raw []byte) []*pb.SeasonalContractEvidence {
	if len(raw) == 0 {
		return nil
	}
	var items []seasonalContractEvidence
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	result := make([]*pb.SeasonalContractEvidence, 0, len(items))
	byID := make(map[int64]*pb.SeasonalContractEvidence, len(items))
	for _, item := range items {
		contract := byID[item.ContractID]
		if contract == nil {
			number := item.ContractNumberSys
			if number == "" {
				number = strings.TrimPrefix(item.Description, "Payment for contract ")
			}
			contract = &pb.SeasonalContractEvidence{
				ContractId:        item.ContractID,
				ContractNumberSys: number,
			}
			byID[item.ContractID] = contract
			result = append(result, contract)
		}
		payments := item.Payments
		if len(payments) == 0 && (item.PlanSum != 0 || item.PlanCreatedAt != "") {
			payments = []seasonalPaymentEvidence{{Sum: item.PlanSum, Date: item.PlanCreatedAt}}
		}
		for _, payment := range payments {
			contract.Payments = append(
				contract.Payments,
				&pb.SeasonalPayment{Sum: payment.Sum, Date: payment.Date},
			)
			contract.PaymentSum += payment.Sum
		}
		if len(payments) == 0 {
			contract.PaymentSum += item.PaymentSum
		}
	}
	return result
}

func evidenceList(raw []byte) []*pb.RiskIndicatorPlanEvidence {
	if len(raw) == 0 {
		return nil
	}
	var list []planEvidence
	if err := json.Unmarshal(raw, &list); err != nil {
		var item planEvidence
		if itemErr := json.Unmarshal(raw, &item); itemErr != nil {
			return nil
		}
		list = []planEvidence{item}
	}

	result := make([]*pb.RiskIndicatorPlanEvidence, 0, len(list))
	for _, item := range list {
		result = append(result, evidenceToProto(item))
	}
	return result
}

func firstEvidence(raw []byte) *pb.RiskIndicatorPlanEvidence {
	list := evidenceList(raw)
	if len(list) == 0 {
		return nil
	}
	return list[0]
}

func evidenceToProto(item planEvidence) *pb.RiskIndicatorPlanEvidence {
	refEnstruName := item.RefEnstruName
	if refEnstruName == nil && item.NormalizedDescription != "" {
		refEnstruName = &item.NormalizedDescription
	}

	planPrice := item.PlanPrice
	if planPrice == 0 {
		planPrice = item.NormalizedPrice
	}
	if planPrice == 0 {
		planPrice = item.Price
	}
	planQuantity := item.PlanQuantity
	if planQuantity == 0 {
		planQuantity = item.NormalizedQuantity
	}
	if planQuantity == 0 {
		planQuantity = item.Count
	}

	return &pb.RiskIndicatorPlanEvidence{
		ContractId:     item.ContractID,
		ContractPlanId: item.ContractPlanID,
		RefEnstruCode:  item.RefEnstruCode,
		RefEnstruName:  refEnstruName,
		RefUnitsCode:   item.RefUnitsCode,
		PlanQuantity:   planQuantity,
		PlanPrice:      planPrice,
		PlanSum:        item.PlanSum,
		Prepayment:     item.Prepayment,
		PlanCreatedAt:  item.PlanCreatedAt,
	}
}

func averageNonSpikeMonth(total, spike float64) float64 {
	return (total - spike) / 11
}

func duplicatePrice(sum float64, count int32) float64 {
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func timeToProto(value *time.Time) *timestamppb.Timestamp {
	if value == nil || value.IsZero() {
		return nil
	}
	return timestamppb.New(*value)
}
