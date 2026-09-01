package riskindicators

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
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
)

var errMissingQueries = errors.New("risk_indicators.Service: database queries are not configured")

type SeasonalIndicator interface {
	List(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error)
	Process(context.Context) (int32, *time.Time, error)
	LastUpdated(context.Context) (*time.Time, error)
}

type DuplicatePlanCostsIndicator interface {
	List(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.DuplicatePlanCost, int64, error)
	Process(context.Context) (int32, *time.Time, error)
	LastUpdated(context.Context) (*time.Time, error)
}

type UnitQuantityIndicator interface {
	List(context.Context, indicatormodel.RiskListFilter) ([]indicatormodel.UnitQuantityAnomaly, int64, error)
	GetComparison(context.Context, int64, int32, int32, []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error)
	Process(context.Context) (int32, *time.Time, error)
	LastUpdated(context.Context) (*time.Time, error)
}

type RoadmapIndicator interface {
	List(context.Context, string, indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapSignal, int64, error)
	Process(context.Context, string) (int32, *time.Time, error)
}

type Repository interface {
	CanAccess(context.Context, []int32, string) (bool, error)
	CheckAccessFlags(context.Context, []int32) ([]indicatormodel.AccessFlag, error)
	ListYears(context.Context, string) ([]int32, error)
	ListTradeMethods(context.Context, string) ([]string, error)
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
	seasonal       SeasonalIndicator
	duplicate      DuplicatePlanCostsIndicator
	unitQuantity   UnitQuantityIndicator
	roadmap        RoadmapIndicator
	indicatorCache indicatorCacheInvalidator
	homeSummary    homeSummaryInvalidator
}

type ProcessResult struct {
	Indicator      string
	ProcessedCount int32
	LastUpdated    *time.Time
}

func NewService(
	repository Repository,
	seasonal SeasonalIndicator,
	duplicate DuplicatePlanCostsIndicator,
	unitQuantity UnitQuantityIndicator,
	roadmap RoadmapIndicator,
	options ...Option,
) *Service {
	service := &Service{
		repository:   repository,
		seasonal:     seasonal,
		duplicate:    duplicate,
		unitQuantity: unitQuantity,
		roadmap:      roadmap,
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
		return nil, apperror.BadRequest(nil, apperror.ReasonInvalidIndicator)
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
) ([]indicatormodel.RoadmapSignal, int, error) {
	const op = "risk_indicators.Service.ListRoadmapSignals"
	if !isRoadmapIndicator(indicator) {
		return nil, 0, apperror.BadRequest(nil, apperror.ReasonInvalidIndicator)
	}
	if err := s.ensureIndicatorAccess(ctx, indicator); err != nil {
		return nil, 0, err
	}
	rows, count, err := s.roadmap.List(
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
	return rows, int(count), nil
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

func (s *Service) ListSeasonalYearEndSpikes(ctx context.Context, filter ListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int, *time.Time, error) {
	const op = "risk_indicators.Service.ListSeasonalYearEndSpikes"
	if err := s.ensureIndicatorAccess(ctx, IndicatorSeasonalYearEndSpike); err != nil {
		return nil, 0, nil, err
	}
	rows, count, err := s.seasonal.List(ctx, repositoryFilter(filter, map[string]string{"ID": "ID", "SPIKE_MONTH": "SPIKE_MONTH", "SPIKE_MONTH_SUM": "SPIKE_MONTH_SUM", "AVERAGE_MONTH_SUM": "AVERAGE_MONTH_SUM", "SPIKE_RATIO": "SPIKE_RATIO", "CONTRACT_COUNT": "CONTRACT_COUNT", "YEAR": "YEAR", "REGION": "REGION"}))
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	lastUpdated, err := s.GetSeasonalYearEndSpikeLastUpdated(ctx)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return rows, int(count), lastUpdated, nil
}

func (s *Service) ListDuplicatePlanCosts(ctx context.Context, filter ListFilter) ([]indicatormodel.DuplicatePlanCost, int, *time.Time, error) {
	const op = "risk_indicators.Service.ListDuplicatePlanCosts"
	if err := s.ensureIndicatorAccess(ctx, IndicatorDuplicatePlanCosts); err != nil {
		return nil, 0, nil, err
	}
	rows, count, err := s.duplicate.List(ctx, repositoryFilter(filter, map[string]string{"ID": "ID", "REF_ENSTRU_CODE": "REF_ENSTRU_CODE", "DUPLICATE_PRICE": "DUPLICATE_PRICE", "DUPLICATE_COUNT": "DUPLICATE_COUNT", "DUPLICATE_SUM": "DUPLICATE_SUM", "YEAR": "YEAR", "REGION": "REGION"}))
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	lastUpdated, err := s.GetDuplicatePlanCostsLastUpdated(ctx)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return rows, int(count), lastUpdated, nil
}

func (s *Service) ListUnitQuantityAnomalies(ctx context.Context, filter ListFilter) ([]indicatormodel.UnitQuantityAnomaly, int, *time.Time, error) {
	const op = "risk_indicators.Service.ListUnitQuantityAnomalies"
	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return nil, 0, nil, err
	}
	rows, count, err := s.unitQuantity.List(ctx, repositoryFilter(filter, map[string]string{"ID": "ID", "REF_ENSTRU_CODE": "REF_ENSTRU_CODE", "QUANTITY": "QUANTITY", "UNIT_PRICE": "UNIT_PRICE", "GROUP_AVG_UNIT_PRICE": "GROUP_AVG_UNIT_PRICE", "ZSCORE": "ZSCORE", "GROUP_SIZE": "GROUP_SIZE", "YEAR": "YEAR", "REGION": "REGION"}))
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	lastUpdated, err := s.GetUnitQuantityAnomaliesLastUpdated(ctx)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return rows, int(count), lastUpdated, nil
}

func (s *Service) GetUnitQuantityAnomalyComparison(ctx context.Context, anomalyID int64, page, limit int32, regionIDs []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int, error) {
	const op = "risk_indicators.Service.GetUnitQuantityAnomalyComparison"
	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return indicatormodel.UnitQuantityAnomaly{}, nil, 0, err
	}
	anomaly, rows, total, err := s.unitQuantity.GetComparison(ctx, anomalyID, page, limit, regionIDs)
	if err != nil {
		if errors.Is(err, indicatormodel.ErrRiskIndicatorNotFound) {
			return indicatormodel.UnitQuantityAnomaly{}, nil, 0, apperror.NotFound(err, apperror.ReasonAnomalyNotFound)
		}
		return indicatormodel.UnitQuantityAnomaly{}, nil, 0, fmt.Errorf("%s: %w", op, err)
	}
	return anomaly, rows, int(total), nil
}

func (s *Service) ProcessSeasonalYearEndSpikes(
	ctx context.Context,
) (int32, *time.Time, error) {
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
) (int32, *time.Time, error) {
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
) (int32, *time.Time, error) {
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

func (s *Service) ProcessIndicator(ctx context.Context, indicator string) (ProcessResult, error) {
	const op = "risk_indicators.Service.ProcessIndicator"

	if s.repository == nil {
		return ProcessResult{}, errMissingQueries
	}

	var process func(context.Context) (int32, *time.Time, error)
	switch indicator {
	case IndicatorSeasonalYearEndSpike:
		process = s.processSeasonalYearEndSpikes
	case IndicatorDuplicatePlanCosts:
		process = s.processDuplicatePlanCosts
	case IndicatorUnitQuantityAnomalies:
		process = s.processUnitQuantityAnomalies
	case IndicatorDirectAwardConcentration:
		process = s.processDirectAwardConcentration
	case IndicatorRepeatedNeed:
		process = s.processRepeatedNeeds
	case IndicatorMultiSupplierFragmentation:
		process = s.processMultiSupplierFragmentation
	case IndicatorPaymentWithoutAct:
		process = s.processPaymentWithoutAct
	case IndicatorSharedSupplierContacts:
		process = s.processSharedSupplierContacts
	case IndicatorAnomalousPrepayment:
		process = s.processAnomalousPrepayments
	default:
		return ProcessResult{}, fmt.Errorf("%s: unsupported indicator %q", op, indicator)
	}

	count, lastUpdated, err := process(ctx)
	if err != nil {
		return ProcessResult{}, fmt.Errorf("%s: process %s: %w", op, indicator, err)
	}
	return ProcessResult{
		Indicator:      indicator,
		ProcessedCount: count,
		LastUpdated:    lastUpdated,
	}, nil
}

func (s *Service) processSeasonalYearEndSpikes(ctx context.Context) (int32, *time.Time, error) {
	const op = "risk_indicators.Service.processSeasonalYearEndSpikes"
	count, lastUpdated, err := s.seasonal.Process(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	return count, lastUpdated, nil
}

func (s *Service) processDuplicatePlanCosts(ctx context.Context) (int32, *time.Time, error) {
	count, lastUpdated, err := s.duplicate.Process(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processDuplicatePlanCosts: %w", err)
	}
	return count, lastUpdated, nil
}

func (s *Service) processUnitQuantityAnomalies(ctx context.Context) (int32, *time.Time, error) {
	count, lastUpdated, err := s.unitQuantity.Process(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processUnitQuantityAnomalies: %w", err)
	}
	return count, lastUpdated, nil
}

func (s *Service) processDirectAwardConcentration(ctx context.Context) (int32, *time.Time, error) {
	count, lastUpdated, err := s.roadmap.Process(ctx, indicatormodel.KeyDirectAwardConcentration)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processDirectAwardConcentration: %w", err)
	}
	return count, lastUpdated, nil
}

func (s *Service) processRepeatedNeeds(ctx context.Context) (int32, *time.Time, error) {
	count, lastUpdated, err := s.roadmap.Process(ctx, indicatormodel.KeyRepeatedNeed)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processRepeatedNeeds: %w", err)
	}
	return count, lastUpdated, nil
}

func (s *Service) processMultiSupplierFragmentation(ctx context.Context) (int32, *time.Time, error) {
	count, lastUpdated, err := s.roadmap.Process(ctx, indicatormodel.KeyMultiSupplierFragmentation)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processMultiSupplierFragmentation: %w", err)
	}
	return count, lastUpdated, nil
}

func (s *Service) processPaymentWithoutAct(ctx context.Context) (int32, *time.Time, error) {
	count, lastUpdated, err := s.roadmap.Process(ctx, indicatormodel.KeyPaymentWithoutAct)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processPaymentWithoutAct: %w", err)
	}
	return count, lastUpdated, nil
}

func (s *Service) processSharedSupplierContacts(ctx context.Context) (int32, *time.Time, error) {
	count, lastUpdated, err := s.roadmap.Process(ctx, indicatormodel.KeySharedSupplierContacts)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processSharedSupplierContacts: %w", err)
	}
	return count, lastUpdated, nil
}

func (s *Service) processAnomalousPrepayments(ctx context.Context) (int32, *time.Time, error) {
	count, lastUpdated, err := s.roadmap.Process(ctx, indicatormodel.KeyAnomalousPrepayment)
	if err != nil {
		return 0, nil, fmt.Errorf("risk_indicators.Service.processAnomalousPrepayments: %w", err)
	}
	return count, lastUpdated, nil
}

func (s *Service) GetSeasonalYearEndSpikeLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.seasonal.LastUpdated(ctx)
}

func (s *Service) GetDuplicatePlanCostsLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.duplicate.LastUpdated(ctx)
}

func (s *Service) GetUnitQuantityAnomaliesLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.unitQuantity.LastUpdated(ctx)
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
		return apperror.AccessDenied(
			fmt.Errorf("%s: indicator %s requires admin role", op, indicator),
			apperror.ReasonAdminRequired,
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
		return apperror.AccessDenied(
			fmt.Errorf("%s: indicator %s access denied", op, indicator),
			apperror.ReasonIndicatorUnavailable,
		)
	}

	return nil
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

func rolesFromContext(ctx context.Context) (auth.UserRoles, error) {
	roles, ok := context_info.GetRoles(ctx)
	if !ok {
		return nil, apperror.AccessDenied(
			fmt.Errorf("risk_indicators: roles not found"),
			apperror.ReasonAuthenticationRequired,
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
