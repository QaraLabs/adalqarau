package riskindicators

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	modelconfig "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/risk_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	IndicatorSeasonalYearEndSpike  = indicatormodel.FeatureSeasonalYearEndSpike
	IndicatorDuplicatePlanCosts    = indicatormodel.FeatureDuplicatePlanCosts
	IndicatorUnitQuantityAnomalies = indicatormodel.FeatureUnitQuantityAnomalies

	indicatorEventSeasonalYearEndSpike  = indicatormodel.LegacyEventSeasonalYearEndSpike
	indicatorEventDuplicatePlanCosts    = indicatormodel.LegacyEventDuplicatePlanCosts
	indicatorEventUnitQuantityAnomalies = indicatormodel.LegacyEventUnitQuantityAnomalies

	seasonalBusinessTimezone = "Asia/Almaty"
	seasonalMinPaymentDate   = "2000-01-01"
)

var errMissingQueries = errors.New("risk_indicators.Service: database queries are not configured")

type ConfigRepository interface {
	GetByKey(ctx context.Context, key string) (*modelconfig.ServiceConfig, error)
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
	queries        Queries
	configRepo     ConfigRepository
	indicatorCache indicatorCacheInvalidator
	homeSummary    homeSummaryInvalidator
}

type ProcessResult struct {
	Indicator      string
	ProcessedCount int32
	LastUpdated    *timestamppb.Timestamp
}

func NewService(queries Queries, configRepo ConfigRepository, options ...Option) *Service {
	service := &Service{
		queries:    queries,
		configRepo: configRepo,
	}
	for _, option := range options {
		option(service)
	}
	return service
}

func (s *Service) AccessibleIndicators(ctx context.Context) (map[string]bool, error) {
	const op = "risk_indicators.Service.AccessibleIndicators"

	if s.queries == nil {
		return nil, errMissingQueries
	}

	roles, err := rolesFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if !roles.IsAdmin() {
		return map[string]bool{}, nil
	}

	rows, err := s.queries.CheckIndicatorAccessFlags(ctx, roleIDs(roles))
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

	if s.queries == nil {
		return nil, errMissingQueries
	}

	roles, err := rolesFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := s.queries.CheckIndicatorAccessFlags(ctx, roleIDs(roles))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	flags := make([]*pb.IndicatorAccessFlag, 0, len(rows))
	for _, row := range rows {
		flags = append(flags, riskAccessFlagToProto(
			row.Indicator,
			row.Enabled,
			row.AllowedRoleIds,
			row.Accessible,
			row.Description,
			row.UpdatedAt,
		))
	}

	return flags, nil
}

func (s *Service) ListSeasonalYearEndSpikeYears(ctx context.Context) ([]int32, error) {
	if err := s.ensureIndicatorAccess(ctx, IndicatorSeasonalYearEndSpike); err != nil {
		return nil, err
	}
	return s.queries.ListSeasonalYearEndSpikeYears(ctx)
}

func (s *Service) ListDuplicatePlanCostYears(ctx context.Context) ([]int32, error) {
	if err := s.ensureIndicatorAccess(ctx, IndicatorDuplicatePlanCosts); err != nil {
		return nil, err
	}
	return s.queries.ListDuplicatePlanCostYears(ctx)
}

func (s *Service) ListUnitQuantityAnomalyYears(ctx context.Context) ([]int32, error) {
	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return nil, err
	}
	return s.queries.ListUnitQuantityAnomalyYears(ctx)
}

func (s *Service) ListSeasonalYearEndSpikes(
	ctx context.Context,
	filter ListFilter,
) ([]*pb.SeasonalYearEndSpike, int, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ListSeasonalYearEndSpikes"

	if err := s.ensureIndicatorAccess(ctx, IndicatorSeasonalYearEndSpike); err != nil {
		return nil, 0, nil, err
	}

	sortField, sortAsc := selectListSort(filter, map[string]string{
		"ID":                "ID",
		"SPIKE_MONTH":       "SPIKE_MONTH",
		"SPIKE_MONTH_SUM":   "SPIKE_MONTH_SUM",
		"AVERAGE_MONTH_SUM": "AVERAGE_MONTH_SUM",
		"SPIKE_RATIO":       "SPIKE_RATIO",
		"CONTRACT_COUNT":    "CONTRACT_COUNT",
	})
	rows, err := s.queries.ListSeasonalYearEndSpikes(ctx, db.ListSeasonalYearEndSpikesParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearch:        lo.EmptyableToPtr(filter.IDSearch),
		SortField:       sortField,
		SortAsc:         sortAsc,
		OffsetCount:     filter.Offset(),
		LimitCount:      filter.Limit,
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: list: %w", op, err)
	}

	count, err := s.queries.CountSeasonalYearEndSpikes(ctx, db.CountSeasonalYearEndSpikesParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearch:        lo.EmptyableToPtr(filter.IDSearch),
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: count: %w", op, err)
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

func (s *Service) ListDuplicatePlanCosts(
	ctx context.Context,
	filter ListFilter,
) ([]*pb.DuplicatePlanCost, int, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ListDuplicatePlanCosts"

	if err := s.ensureIndicatorAccess(ctx, IndicatorDuplicatePlanCosts); err != nil {
		return nil, 0, nil, err
	}

	sortField, sortAsc := selectListSort(filter, map[string]string{
		"ID":              "ID",
		"REF_ENSTRU_CODE": "REF_ENSTRU_CODE",
		"DUPLICATE_PRICE": "DUPLICATE_PRICE",
		"DUPLICATE_COUNT": "DUPLICATE_COUNT",
		"DUPLICATE_SUM":   "DUPLICATE_SUM",
	})
	rows, err := s.queries.ListDuplicatePlanCosts(ctx, db.ListDuplicatePlanCostsParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		TruCode:         lo.EmptyableToPtr(filter.TruCode),
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearch:        lo.EmptyableToPtr(filter.IDSearch),
		SortField:       sortField,
		SortAsc:         sortAsc,
		OffsetCount:     filter.Offset(),
		LimitCount:      filter.Limit,
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: list: %w", op, err)
	}

	count, err := s.queries.CountDuplicatePlanCosts(ctx, db.CountDuplicatePlanCostsParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		TruCode:         lo.EmptyableToPtr(filter.TruCode),
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearch:        lo.EmptyableToPtr(filter.IDSearch),
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: count: %w", op, err)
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

func (s *Service) ListUnitQuantityAnomalies(
	ctx context.Context,
	filter ListFilter,
) ([]*pb.UnitQuantityAnomaly, int, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ListUnitQuantityAnomalies"

	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return nil, 0, nil, err
	}

	idSearchID := parseIDSearch(filter.IDSearch)
	sortField, sortAsc := selectListSort(filter, map[string]string{
		"ID":                   "ID",
		"REF_ENSTRU_CODE":      "REF_ENSTRU_CODE",
		"QUANTITY":             "QUANTITY",
		"UNIT_PRICE":           "UNIT_PRICE",
		"GROUP_AVG_UNIT_PRICE": "GROUP_AVG_UNIT_PRICE",
		"ZSCORE":               "ZSCORE",
		"GROUP_SIZE":           "GROUP_SIZE",
	})
	rows, err := s.queries.ListUnitQuantityAnomalies(ctx, db.ListUnitQuantityAnomaliesParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		TruCode:         lo.EmptyableToPtr(filter.TruCode),
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearchID:      idSearchID,
		IDSearchText:    lo.EmptyableToPtr(filter.IDSearch),
		SortField:       sortField,
		SortAsc:         sortAsc,
		OffsetCount:     filter.Offset(),
		LimitCount:      filter.Limit,
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: list: %w", op, err)
	}

	count, err := s.queries.CountUnitQuantityAnomalies(ctx, db.CountUnitQuantityAnomaliesParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		TruCode:         lo.EmptyableToPtr(filter.TruCode),
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearchID:      idSearchID,
		IDSearchText:    lo.EmptyableToPtr(filter.IDSearch),
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: count: %w", op, err)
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

func (s *Service) GetUnitQuantityAnomalyComparison(
	ctx context.Context,
	anomalyID int64,
	page, limit int32,
	regionIDs []int32,
) (*pb.UnitQuantityAnomaly, []*pb.UnitQuantityComparisonPosition, int, error) {
	const op = "risk_indicators.Service.GetUnitQuantityAnomalyComparison"

	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return nil, nil, 0, err
	}
	row, err := s.queries.GetUnitQuantityAnomalyForComparison(
		ctx,
		db.GetUnitQuantityAnomalyForComparisonParams{
			AnomalyID: anomalyID,
			RegionIds: regionIDs,
		},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, 0, human_error.NotFound(err, "Аномалия не найдена")
		}
		return nil, nil, 0, fmt.Errorf("%s: anomaly: %w", op, err)
	}
	anomaly := unitQuantityComparisonAnomalyToProto(row)
	total := int64(row.GroupSize)
	if regionIDs != nil {
		total, err = s.queries.CountUnitQuantityAnomalyComparison(
			ctx,
			db.CountUnitQuantityAnomalyComparisonParams{
				RefEnstruCode: row.RefEnstruCode,
				RefUnitsCode:  row.RefUnitsCode,
				Year:          row.Year,
				RegionIds:     regionIDs,
			},
		)
		if err != nil {
			return nil, nil, 0, fmt.Errorf("%s: count positions: %w", op, err)
		}
	}
	rows, err := s.queries.ListUnitQuantityAnomalyComparison(
		ctx,
		db.ListUnitQuantityAnomalyComparisonParams{
			TargetContractPlanID: row.ContractPlanID,
			TargetContractID:     row.ContractID,
			RefEnstruCode:        row.RefEnstruCode,
			RefUnitsCode:         row.RefUnitsCode,
			Year:                 row.Year,
			RegionIds:            regionIDs,
			OffsetCount:          (int64(page) - 1) * int64(limit),
			LimitCount:           int64(limit),
		},
	)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("%s: positions: %w", op, err)
	}
	positions := make([]*pb.UnitQuantityComparisonPosition, 0, len(rows))
	for _, item := range rows {
		name := item.RefEnstruName
		positions = append(positions, &pb.UnitQuantityComparisonPosition{
			ContractId:     item.ContractID,
			ContractPlanId: item.ContractPlanID,
			Customer: customer(
				item.CustomerBin,
				item.CustomerName,
				item.CustomerFullName,
				item.CustomerNameKk,
				item.CustomerFullNameKk,
			),
			Supplier: supplier(
				item.SupplierBin,
				item.SupplierName,
				item.SupplierFullName,
				item.SupplierNameKk,
				item.SupplierFullNameKk,
			),
			RegionId:      item.RegionID,
			Year:          item.Year,
			RefEnstruCode: item.RefEnstruCode,
			RefEnstruName: &name,
			RefUnitsCode:  item.RefUnitsCode,
			Quantity:      item.Quantity,
			Amount:        item.Amount,
			UnitPrice:     item.UnitPrice,
			Suspicious:    item.Suspicious,
		})
	}
	return anomaly, positions, int(total), nil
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

	if s.queries == nil {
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

func (s *Service) processSeasonalYearEndSpikes(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.processSeasonalYearEndSpikes"

	minPaymentDate, asOfExclusive, err := seasonalPaymentWindow(time.Now())
	if err != nil {
		return 0, nil, fmt.Errorf("%s: payment window: %w", op, err)
	}

	row, err := s.queries.ProcessSeasonalYearEndSpike(ctx, db.ProcessSeasonalYearEndSpikeParams{
		BusinessTimezone: seasonalBusinessTimezone,
		MinPaymentDate:   minPaymentDate,
		AsOfExclusive:    asOfExclusive,
		MinTotalSum: s.configFloat(
			ctx,
			modelconfig.KeySeasonalYearEndMinTotalSum,
			modelconfig.DefaultSeasonalYearEndMinTotalSum,
		),
		MinPaymentCount: int32(
			s.configInt(
				ctx,
				modelconfig.KeySeasonalYearEndMinPaymentCount,
				modelconfig.DefaultSeasonalYearEndMinPaymentCount,
			),
		),
		DecemberShareThreshold: s.configFloat(
			ctx,
			modelconfig.KeySeasonalYearEndDecemberShareThreshold,
			modelconfig.DefaultSeasonalYearEndDecemberShareThreshold,
		),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	lastUpdated, err := s.GetSeasonalYearEndSpikeLastUpdated(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return int32(row.ProcessedCount), timeToProto(lastUpdated), nil
}

func seasonalPaymentWindow(now time.Time) (pgtype.Date, pgtype.Timestamptz, error) {
	location, err := time.LoadLocation(seasonalBusinessTimezone)
	if err != nil {
		return pgtype.Date{}, pgtype.Timestamptz{}, fmt.Errorf("load business timezone: %w", err)
	}
	minPaymentDate, err := time.Parse(time.DateOnly, seasonalMinPaymentDate)
	if err != nil {
		return pgtype.Date{}, pgtype.Timestamptz{}, fmt.Errorf("parse minimum payment date: %w", err)
	}
	businessDate := now.In(location)
	asOfExclusive := time.Date(
		businessDate.Year(),
		businessDate.Month(),
		businessDate.Day()+1,
		0,
		0,
		0,
		0,
		location,
	)
	return pgtype.Date{Time: minPaymentDate, Valid: true}, pgtype.Timestamptz{
		Time:  asOfExclusive,
		Valid: true,
	}, nil
}

func (s *Service) processDuplicatePlanCosts(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.processDuplicatePlanCosts"

	row, err := s.queries.ProcessDuplicatePlanCosts(
		ctx,
		int32(
			s.configInt(
				ctx,
				modelconfig.KeyDuplicatePlanCostsMinDuplicateCount,
				modelconfig.DefaultDuplicatePlanCostsMinDuplicateCount,
			),
		),
	)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	lastUpdated, err := s.GetDuplicatePlanCostsLastUpdated(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return int32(row.ProcessedCount), timeToProto(lastUpdated), nil
}

func (s *Service) processUnitQuantityAnomalies(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.processUnitQuantityAnomalies"

	row, err := s.queries.ProcessUnitQuantityAnomalies(ctx, db.ProcessUnitQuantityAnomaliesParams{
		MinGroupSize: int32(
			s.configInt(
				ctx,
				modelconfig.KeyUnitQuantityAnomalyMinGroupSize,
				modelconfig.DefaultUnitQuantityAnomalyMinGroupSize,
			),
		),
		ZscoreThreshold: s.configFloat(
			ctx,
			modelconfig.KeyUnitQuantityAnomalyZscoreThreshold,
			modelconfig.DefaultUnitQuantityAnomalyZscoreThreshold,
		),
	})
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	lastUpdated, err := s.GetUnitQuantityAnomaliesLastUpdated(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return int32(row.ProcessedCount), timeToProto(lastUpdated), nil
}

func (s *Service) UpdateSeasonalYearEndSpike(ctx context.Context, req UpdateRequest) error {
	const op = "risk_indicators.Service.UpdateSeasonalYearEndSpike"

	if err := s.ensureIndicatorAccess(ctx, IndicatorSeasonalYearEndSpike); err != nil {
		return err
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}

	updateErr := s.queries.UpdateSeasonalYearEndSpikeStatus(
		ctx,
		db.UpdateSeasonalYearEndSpikeStatusParams{
			Indicator:   indicatorEventSeasonalYearEndSpike,
			EventStatus: req.Status,
			Login:       ctxInfo.Username,
			CreatedAt:   pgtype.Timestamptz{Time: time.Now(), Valid: true},
			Reason:      req.Reason,
			Status:      req.Status,
			InProgress:  int32(common.InProgress),
			AssignedTo:  req.AssignedTo,
			InReview:    int32(common.InReview),
			ID:          req.ID,
			E2eRunID:    context_info.E2ERunIDPtr(ctx),
		},
	)
	if updateErr != nil {
		return fmt.Errorf("%s: %w", op, updateErr)
	}
	s.invalidateIndicatorSummaries(ctx, IndicatorSeasonalYearEndSpike)

	return nil
}

func (s *Service) UpdateDuplicatePlanCost(ctx context.Context, req UpdateRequest) error {
	const op = "risk_indicators.Service.UpdateDuplicatePlanCost"

	if err := s.ensureIndicatorAccess(ctx, IndicatorDuplicatePlanCosts); err != nil {
		return err
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}

	updateErr := s.queries.UpdateDuplicatePlanCostStatus(
		ctx,
		db.UpdateDuplicatePlanCostStatusParams{
			Indicator:   indicatorEventDuplicatePlanCosts,
			EventStatus: req.Status,
			Login:       ctxInfo.Username,
			CreatedAt:   pgtype.Timestamptz{Time: time.Now(), Valid: true},
			Reason:      req.Reason,
			Status:      req.Status,
			InProgress:  int32(common.InProgress),
			AssignedTo:  req.AssignedTo,
			InReview:    int32(common.InReview),
			ID:          req.ID,
			E2eRunID:    context_info.E2ERunIDPtr(ctx),
		},
	)
	if updateErr != nil {
		return fmt.Errorf("%s: %w", op, updateErr)
	}
	s.invalidateIndicatorSummaries(ctx, IndicatorDuplicatePlanCosts)

	return nil
}

func (s *Service) UpdateUnitQuantityAnomaly(ctx context.Context, req UpdateRequest) error {
	const op = "risk_indicators.Service.UpdateUnitQuantityAnomaly"

	if err := s.ensureIndicatorAccess(ctx, IndicatorUnitQuantityAnomalies); err != nil {
		return err
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}

	updateErr := s.queries.UpdateUnitQuantityAnomalyStatus(
		ctx,
		db.UpdateUnitQuantityAnomalyStatusParams{
			Indicator:   indicatorEventUnitQuantityAnomalies,
			EventStatus: req.Status,
			Login:       ctxInfo.Username,
			CreatedAt:   pgtype.Timestamptz{Time: time.Now(), Valid: true},
			Reason:      req.Reason,
			Status:      req.Status,
			InProgress:  int32(common.InProgress),
			AssignedTo:  req.AssignedTo,
			InReview:    int32(common.InReview),
			ID:          req.ID,
			E2eRunID:    context_info.E2ERunIDPtr(ctx),
		},
	)
	if updateErr != nil {
		return fmt.Errorf("%s: %w", op, updateErr)
	}
	s.invalidateIndicatorSummaries(ctx, IndicatorUnitQuantityAnomalies)

	return nil
}

func (s *Service) invalidateIndicatorSummaries(ctx context.Context, indicator string) {
	if context_info.IsE2E(ctx) {
		return
	}
	if s.indicatorCache != nil {
		s.indicatorCache.InvalidateIndicator(ctx, indicator)
	}
	if s.homeSummary != nil {
		s.homeSummary.InvalidateIndicatorSummaries()
	}
}

func (s *Service) GetSeasonalYearEndSpikeLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.getLastUpdated(ctx, s.queries.GetSeasonalYearEndSpikeLastUpdated)
}

func (s *Service) GetDuplicatePlanCostsLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.getLastUpdated(ctx, s.queries.GetDuplicatePlanCostsLastUpdated)
}

func (s *Service) GetUnitQuantityAnomaliesLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.getLastUpdated(ctx, s.queries.GetUnitQuantityAnomaliesLastUpdated)
}

func (s *Service) ensureIndicatorAccess(ctx context.Context, indicator string) error {
	const op = "risk_indicators.Service.ensureIndicatorAccess"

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

	if s.queries == nil {
		return errMissingQueries
	}

	allowed, err := s.queries.CanAccessIndicator(ctx, db.CanAccessIndicatorParams{
		RoleIds:   roleIDs(roles),
		Indicator: indicator,
	})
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

func (s *Service) getLastUpdated(
	ctx context.Context,
	fetch func(context.Context) (pgtype.Timestamptz, error),
) (*time.Time, error) {
	if s.queries == nil {
		return nil, errMissingQueries
	}
	value, err := fetch(ctx)
	if err != nil {
		return nil, err
	}
	return sqlcutil.TimestamptzPtr(value), nil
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
	Status         int32
	RegionIDs      []int32
	CustomerSearch string
	SupplierSearch string
	IDSearch       string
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

type UpdateRequest struct {
	ID         int64
	Status     int32
	Reason     *string
	AssignedTo *string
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

func statusPtr(status int32) *int32 {
	if status == 0 {
		defaultStatus := int32(pbshared.IndicatorStatus_INDICATOR_STATUS_IN_REVIEW)
		return &defaultStatus
	}
	return &status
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

func riskAccessFlagToProto(
	indicator string,
	enabled bool,
	allowedRoleIDs []int32,
	accessible bool,
	description string,
	updatedAt pgtype.Timestamptz,
) *pb.IndicatorAccessFlag {
	return &pb.IndicatorAccessFlag{
		Indicator:    indicatorToProto(indicator),
		Enabled:      enabled,
		AllowedRoles: roleIDsToProto(allowedRoleIDs),
		Accessible:   accessible,
		Description:  description,
		UpdatedAt:    timeToProto(sqlcutil.TimestamptzPtr(updatedAt)),
	}
}

func indicatorToProto(indicator string) pbshared.SortIndicator {
	switch indicator {
	case IndicatorSeasonalYearEndSpike:
		return pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE
	case IndicatorDuplicatePlanCosts:
		return pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS
	case IndicatorUnitQuantityAnomalies:
		return pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES
	default:
		return pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED
	}
}

func roleIDsToProto(roleIDs []int32) []pbshared.UserRole {
	roles := make([]pbshared.UserRole, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		roles = append(roles, auth.UserRole(roleID).ToProto())
	}
	return roles
}

func seasonalYearEndSpikeToProto(row db.ListSeasonalYearEndSpikesRow) *pb.SeasonalYearEndSpike {
	return &pb.SeasonalYearEndSpike{
		Id: row.ID,
		Customer: customer(
			row.CustomerBin,
			row.CustomerName,
			row.CustomerFullName,
			row.CustomerNameKk,
			row.CustomerFullNameKk,
		),
		Supplier: supplier(
			row.SupplierBin,
			row.SupplierName,
			row.SupplierFullName,
			row.SupplierNameKk,
			row.SupplierFullNameKk,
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
		Status:          pbshared.IndicatorStatus(row.Status),
		Reason:          row.Reason,
		AssignedTo:      row.AssignedTo,
		AssignedToName:  row.AssignedToName,
	}
}

func duplicatePlanCostToProto(row db.ListDuplicatePlanCostsRow) *pb.DuplicatePlanCost {
	return &pb.DuplicatePlanCost{
		Id: row.ID,
		Customer: customer(
			row.CustomerBin,
			row.CustomerName,
			row.CustomerFullName,
			row.CustomerNameKk,
			row.CustomerFullNameKk,
		),
		Supplier: supplier(
			row.SupplierBin,
			row.SupplierName,
			row.SupplierFullName,
			row.SupplierNameKk,
			row.SupplierFullNameKk,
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
		Status:         pbshared.IndicatorStatus(row.Status),
		Reason:         row.Reason,
		AssignedTo:     row.AssignedTo,
		AssignedToName: row.AssignedToName,
	}
}

func unitQuantityComparisonAnomalyToProto(
	row db.GetUnitQuantityAnomalyForComparisonRow,
) *pb.UnitQuantityAnomaly {
	return &pb.UnitQuantityAnomaly{
		Id: row.ID,
		Customer: customer(
			row.CustomerBin,
			row.CustomerName,
			row.CustomerFullName,
			row.CustomerNameKk,
			row.CustomerFullNameKk,
		),
		Supplier: supplier(
			row.SupplierBin,
			row.SupplierName,
			row.SupplierFullName,
			row.SupplierNameKk,
			row.SupplierFullNameKk,
		),
		RegionId:             row.RegionID,
		Year:                 row.Year,
		RefEnstruCode:        row.RefEnstruCode,
		RefEnstruName:        row.RefEnstruName,
		RefUnitsCode:         row.RefUnitsCode,
		PlanEvidence:         firstEvidence(row.Evidence),
		Status:               pbshared.IndicatorStatus(row.Status),
		Reason:               row.Reason,
		AssignedTo:           row.AssignedTo,
		AssignedToName:       row.AssignedToName,
		Quantity:             row.Quantity,
		Amount:               row.Amount,
		UnitPrice:            row.UnitPrice,
		GroupAvgUnitPrice:    row.GroupAvgUnitPrice,
		GroupStddevUnitPrice: row.GroupStddevUnitPrice,
		Zscore:               row.Zscore,
		GroupSize:            row.GroupSize,
	}
}

func unitQuantityAnomalyToProto(row db.ListUnitQuantityAnomaliesRow) *pb.UnitQuantityAnomaly {
	return &pb.UnitQuantityAnomaly{
		Id: row.ID,
		Customer: customer(
			row.CustomerBin,
			row.CustomerName,
			row.CustomerFullName,
			row.CustomerNameKk,
			row.CustomerFullNameKk,
		),
		Supplier: supplier(
			row.SupplierBin,
			row.SupplierName,
			row.SupplierFullName,
			row.SupplierNameKk,
			row.SupplierFullNameKk,
		),
		RegionId:             row.RegionID,
		Year:                 row.Year,
		RefEnstruCode:        row.RefEnstruCode,
		RefEnstruName:        row.RefEnstruName,
		RefUnitsCode:         row.RefUnitsCode,
		PlanEvidence:         firstEvidence(row.Evidence),
		Status:               pbshared.IndicatorStatus(row.Status),
		Reason:               row.Reason,
		AssignedTo:           row.AssignedTo,
		AssignedToName:       row.AssignedToName,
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
