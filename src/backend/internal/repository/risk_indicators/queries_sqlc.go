package riskindicators

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type Queries interface {
	CanAccessIndicator(ctx context.Context, arg db.CanAccessIndicatorParams) (bool, error)
	CheckIndicatorAccessFlags(ctx context.Context, roleIDs []int32) ([]db.CheckIndicatorAccessFlagsRow, error)
	CountDuplicatePlanCosts(ctx context.Context, arg db.CountDuplicatePlanCostsParams) (int64, error)
	CountSeasonalYearEndSpikes(ctx context.Context, arg db.CountSeasonalYearEndSpikesParams) (int64, error)
	CountUnitQuantityAnomalies(ctx context.Context, arg db.CountUnitQuantityAnomaliesParams) (int64, error)
	CountUnitQuantityAnomalyComparison(ctx context.Context, arg db.CountUnitQuantityAnomalyComparisonParams) (int64, error)
	GetDuplicatePlanCostsLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetSeasonalYearEndSpikeLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetUnitQuantityAnomaliesLastUpdated(ctx context.Context) (pgtype.Timestamptz, error)
	GetUnitQuantityAnomalyForComparison(ctx context.Context, arg db.GetUnitQuantityAnomalyForComparisonParams) (db.GetUnitQuantityAnomalyForComparisonRow, error)
	ListDuplicatePlanCostYears(ctx context.Context) ([]int32, error)
	ListDuplicatePlanCosts(ctx context.Context, arg db.ListDuplicatePlanCostsParams) ([]db.ListDuplicatePlanCostsRow, error)
	ListIndicatorAccessFlags(ctx context.Context) ([]db.IndicatorAccessFlag, error)
	ListSeasonalYearEndSpikeYears(ctx context.Context) ([]int32, error)
	ListSeasonalYearEndSpikes(ctx context.Context, arg db.ListSeasonalYearEndSpikesParams) ([]db.ListSeasonalYearEndSpikesRow, error)
	ListUnitQuantityAnomalies(ctx context.Context, arg db.ListUnitQuantityAnomaliesParams) ([]db.ListUnitQuantityAnomaliesRow, error)
	ListUnitQuantityAnomalyComparison(ctx context.Context, arg db.ListUnitQuantityAnomalyComparisonParams) ([]db.ListUnitQuantityAnomalyComparisonRow, error)
	ListUnitQuantityAnomalyYears(ctx context.Context) ([]int32, error)
	ProcessDuplicatePlanCosts(ctx context.Context, minDuplicateCount int32) (db.ProcessDuplicatePlanCostsRow, error)
	ProcessSeasonalYearEndSpike(ctx context.Context, arg db.ProcessSeasonalYearEndSpikeParams) (db.ProcessSeasonalYearEndSpikeRow, error)
	ProcessUnitQuantityAnomalies(ctx context.Context, arg db.ProcessUnitQuantityAnomaliesParams) (db.ProcessUnitQuantityAnomaliesRow, error)
	UpdateDuplicatePlanCostStatus(ctx context.Context, arg db.UpdateDuplicatePlanCostStatusParams) error
	UpdateSeasonalYearEndSpikeStatus(ctx context.Context, arg db.UpdateSeasonalYearEndSpikeStatusParams) error
	UpdateUnitQuantityAnomalyStatus(ctx context.Context, arg db.UpdateUnitQuantityAnomalyStatusParams) error
}
