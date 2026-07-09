package riskindicators

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	modelconfig "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/risk_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

const (
	IndicatorSeasonalYearEndSpike    = "seasonal_year_end_spike"
	IndicatorDuplicatePlanCosts      = "duplicate_plan_costs"
	IndicatorUnitQuantityAnomalies   = "unit_quantity_anomalies"
	IndicatorPrePaymentSumMultiplier = "pre_payment_sum_multiplier"

	indicatorEventSeasonalYearEndSpike    int32 = 11
	indicatorEventDuplicatePlanCosts      int32 = 12
	indicatorEventUnitQuantityAnomalies   int32 = 13
	indicatorEventPrePaymentSumMultiplier int32 = 14
)

var errMissingQueries = errors.New("risk_indicators.Service: database queries are not configured")

type ConfigRepository interface {
	GetByKey(ctx context.Context, key string) (*modelconfig.ServiceConfig, error)
}

type Service struct {
	queries    *db.Queries
	configRepo ConfigRepository
}

type ProcessResult struct {
	Indicator     string
	UpsertedCount int32
	LastUpdated   *timestamppb.Timestamp
}

func NewService(queries *db.Queries, configRepo ConfigRepository) *Service {
	return &Service{
		queries:    queries,
		configRepo: configRepo,
	}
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

func (s *Service) ListPrePaymentSumMultiplierYears(ctx context.Context) ([]int32, error) {
	if err := s.ensureIndicatorAccess(ctx, IndicatorPrePaymentSumMultiplier); err != nil {
		return nil, err
	}
	return s.queries.ListPrePaymentSumMultiplierYears(ctx)
}

func (s *Service) ListSeasonalYearEndSpikes(
	ctx context.Context,
	filter ListFilter,
) ([]*pb.SeasonalYearEndSpike, int, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ListSeasonalYearEndSpikes"

	if err := s.ensureIndicatorAccess(ctx, IndicatorSeasonalYearEndSpike); err != nil {
		return nil, 0, nil, err
	}

	rows, err := s.queries.ListSeasonalYearEndSpikes(ctx, db.ListSeasonalYearEndSpikesParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearch:        lo.EmptyableToPtr(filter.IDSearch),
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

	rows, err := s.queries.ListDuplicatePlanCosts(ctx, db.ListDuplicatePlanCostsParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		TruCode:         lo.EmptyableToPtr(filter.TruCode),
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearch:        lo.EmptyableToPtr(filter.IDSearch),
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

func (s *Service) ListPrePaymentSumMultipliers(
	ctx context.Context,
	filter ListFilter,
) ([]*pb.PrePaymentSumMultiplier, int, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ListPrePaymentSumMultipliers"

	if err := s.ensureIndicatorAccess(ctx, IndicatorPrePaymentSumMultiplier); err != nil {
		return nil, 0, nil, err
	}

	idSearchID := parseIDSearch(filter.IDSearch)
	rows, err := s.queries.ListPrePaymentSumMultipliers(ctx, db.ListPrePaymentSumMultipliersParams{
		Status:          statusPtr(filter.Status),
		Year:            yearPtr(filter.Year),
		RegionIds:       filter.RegionIDs,
		TradeMethodName: nil,
		CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
		SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
		IDSearchID:      idSearchID,
		IDSearchText:    lo.EmptyableToPtr(filter.IDSearch),
		OffsetCount:     filter.Offset(),
		LimitCount:      filter.Limit,
	})
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: list: %w", op, err)
	}

	count, err := s.queries.CountPrePaymentSumMultipliers(
		ctx,
		db.CountPrePaymentSumMultipliersParams{
			Status:          statusPtr(filter.Status),
			Year:            yearPtr(filter.Year),
			RegionIds:       filter.RegionIDs,
			TradeMethodName: nil,
			CustomerSearch:  lo.EmptyableToPtr(filter.CustomerSearch),
			SupplierSearch:  lo.EmptyableToPtr(filter.SupplierSearch),
			IDSearchID:      idSearchID,
			IDSearchText:    lo.EmptyableToPtr(filter.IDSearch),
		},
	)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: count: %w", op, err)
	}

	items := make([]*pb.PrePaymentSumMultiplier, 0, len(rows))
	for _, row := range rows {
		items = append(items, prePaymentSumMultiplierToProto(row))
	}

	lastUpdated, err := s.GetPrePaymentSumMultipliersLastUpdated(ctx)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}

	return items, int(count), timeToProto(lastUpdated), nil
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

func (s *Service) ProcessPrePaymentSumMultipliers(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.ProcessPrePaymentSumMultipliers"

	if err := s.ensureIndicatorAccess(ctx, IndicatorPrePaymentSumMultiplier); err != nil {
		return 0, nil, err
	}

	count, lastUpdated, err := s.processPrePaymentSumMultipliers(ctx)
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
		{
			indicator: IndicatorPrePaymentSumMultiplier,
			process:   s.processPrePaymentSumMultipliers,
		},
	}

	results := make([]ProcessResult, 0, len(processors))
	for _, processor := range processors {
		count, lastUpdated, err := processor.process(ctx)
		if err != nil {
			return nil, fmt.Errorf("%s: process %s: %w", op, processor.indicator, err)
		}
		results = append(results, ProcessResult{
			Indicator:     processor.indicator,
			UpsertedCount: count,
			LastUpdated:   lastUpdated,
		})
	}

	return results, nil
}

func (s *Service) processSeasonalYearEndSpikes(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.processSeasonalYearEndSpikes"

	row, err := s.queries.ProcessSeasonalYearEndSpike(ctx, db.ProcessSeasonalYearEndSpikeParams{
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
	return int32(row.UpsertedCount), timeToProto(lastUpdated), nil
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
	return int32(row.UpsertedCount), timeToProto(lastUpdated), nil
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
	return int32(row.UpsertedCount), timeToProto(lastUpdated), nil
}

func (s *Service) processPrePaymentSumMultipliers(
	ctx context.Context,
) (int32, *timestamppb.Timestamp, error) {
	const op = "risk_indicators.Service.processPrePaymentSumMultipliers"

	row, err := s.queries.ProcessPrePaymentSumMultipliers(
		ctx,
		db.ProcessPrePaymentSumMultipliersParams{
			PaymentDays: int32(
				s.configInt(
					ctx,
					modelconfig.KeyPrePaymentSumMultiplierPaymentDays,
					modelconfig.DefaultPrePaymentSumMultiplierPaymentDays,
				),
			),
			GrowthThreshold: s.configFloat(
				ctx,
				modelconfig.KeyPrePaymentSumMultiplierGrowthThreshold,
				modelconfig.DefaultPrePaymentSumMultiplierGrowthThreshold,
			),
		},
	)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: %w", op, err)
	}
	lastUpdated, err := s.GetPrePaymentSumMultipliersLastUpdated(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%s: last updated: %w", op, err)
	}
	return int32(row.UpsertedCount), timeToProto(lastUpdated), nil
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

	updateErr := s.queries.UpdateSeasonalYearEndSpikeStatus(ctx, db.UpdateSeasonalYearEndSpikeStatusParams{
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
	})
	if updateErr != nil {
		return fmt.Errorf("%s: %w", op, updateErr)
	}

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

	updateErr := s.queries.UpdateDuplicatePlanCostStatus(ctx, db.UpdateDuplicatePlanCostStatusParams{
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
	})
	if updateErr != nil {
		return fmt.Errorf("%s: %w", op, updateErr)
	}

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

	updateErr := s.queries.UpdateUnitQuantityAnomalyStatus(ctx, db.UpdateUnitQuantityAnomalyStatusParams{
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
	})
	if updateErr != nil {
		return fmt.Errorf("%s: %w", op, updateErr)
	}

	return nil
}

func (s *Service) UpdatePrePaymentSumMultiplier(ctx context.Context, req UpdateRequest) error {
	const op = "risk_indicators.Service.UpdatePrePaymentSumMultiplier"

	if err := s.ensureIndicatorAccess(ctx, IndicatorPrePaymentSumMultiplier); err != nil {
		return err
	}

	ctxInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(err, human_error.MsgAccessDeniedAuthenticationRequired)
	}

	updateErr := s.queries.UpdatePrePaymentSumMultiplierStatus(ctx, db.UpdatePrePaymentSumMultiplierStatusParams{
		Indicator:   indicatorEventPrePaymentSumMultiplier,
		EventStatus: req.Status,
		Login:       ctxInfo.Username,
		CreatedAt:   pgtype.Timestamptz{Time: time.Now(), Valid: true},
		Reason:      req.Reason,
		Status:      req.Status,
		InProgress:  int32(common.InProgress),
		AssignedTo:  req.AssignedTo,
		InReview:    int32(common.InReview),
		ID:          req.ID,
	})
	if updateErr != nil {
		return fmt.Errorf("%s: %w", op, updateErr)
	}

	return nil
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

func (s *Service) GetPrePaymentSumMultipliersLastUpdated(ctx context.Context) (*time.Time, error) {
	return s.getLastUpdated(ctx, s.queries.GetPrePaymentSumMultipliersLastUpdated)
}

func (s *Service) ensureIndicatorAccess(ctx context.Context, indicator string) error {
	const op = "risk_indicators.Service.ensureIndicatorAccess"

	if s.queries == nil {
		return errMissingQueries
	}

	roles, err := rolesFromContext(ctx)
	if err != nil {
		return err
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
}

func (f ListFilter) Offset() int32 {
	return (f.Page - 1) * f.Limit
}

type UpdateRequest struct {
	ID         int64
	Status     int32
	Reason     *string
	AssignedTo *string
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
	case IndicatorPrePaymentSumMultiplier:
		return pbshared.SortIndicator_SORT_INDICATOR_PRE_PAYMENT_SUM_MULTIPLIER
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
		Id:              row.ID,
		Customer:        customer(row.CustomerBin),
		Supplier:        supplier(row.SupplierBin),
		RegionId:        row.RegionID,
		Year:            row.Year,
		SpikeMonth:      12,
		SpikeMonthSum:   row.DecemberSum,
		AverageMonthSum: averageNonSpikeMonth(row.TotalSum, row.DecemberSum),
		SpikeRatio:      row.DecemberShare,
		YearTotalSum:    row.TotalSum,
		ContractCount:   row.ContractCount,
		PlanEvidence:    evidenceList(row.Evidence),
		Status:          pbshared.IndicatorStatus(row.Status),
		Reason:          row.Reason,
		AssignedTo:      row.AssignedTo,
		AssignedToName:  row.AssignedToName,
	}
}

func duplicatePlanCostToProto(row db.ListDuplicatePlanCostsRow) *pb.DuplicatePlanCost {
	return &pb.DuplicatePlanCost{
		Id:             row.ID,
		Customer:       customer(row.CustomerBin),
		Supplier:       supplier(row.SupplierBin),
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

func unitQuantityAnomalyToProto(row db.ListUnitQuantityAnomaliesRow) *pb.UnitQuantityAnomaly {
	return &pb.UnitQuantityAnomaly{
		Id:                   row.ID,
		Customer:             customer(row.CustomerBin),
		Supplier:             supplier(row.SupplierBin),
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

func prePaymentSumMultiplierToProto(
	row db.ListPrePaymentSumMultipliersRow,
) *pb.PrePaymentSumMultiplier {
	return &pb.PrePaymentSumMultiplier{
		Id:                   row.ID,
		Customer:             customer(row.CustomerBin),
		Supplier:             supplier(row.SupplierBin),
		RegionId:             row.RegionID,
		Year:                 row.Year,
		PrepaymentSum:        row.EarlyPaymentSum,
		PlanSum:              row.ContractSum,
		PrepaymentMultiplier: row.PaymentMultiplier,
		PrepaymentPercentage: percentage(row.EarlyPaymentSum, row.ContractSum),
		PlanEvidence:         firstEvidence(row.Evidence),
		Status:               pbshared.IndicatorStatus(row.Status),
		Reason:               row.Reason,
		AssignedTo:           row.AssignedTo,
		AssignedToName:       row.AssignedToName,
	}
}

func customer(bin string) *pbshared.Customer {
	return &pbshared.Customer{Bin: bin}
}

func supplier(bin string) *pbshared.Supplier {
	return &pbshared.Supplier{Bin: bin}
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

func percentage(numerator, denominator float64) float64 {
	if denominator == 0 {
		return 0
	}
	return numerator / denominator
}

func timeToProto(value *time.Time) *timestamppb.Timestamp {
	if value == nil || value.IsZero() {
		return nil
	}
	return timestamppb.New(*value)
}
