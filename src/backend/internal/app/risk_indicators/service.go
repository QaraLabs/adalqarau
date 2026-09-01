package riskindicators

import (
	"context"
	"time"

	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	riskindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
)

type riskIndicatorsService interface {
	ListSeasonalYearEndSpikeYears(context.Context) ([]int32, error)
	ListDuplicatePlanCostYears(context.Context) ([]int32, error)
	ListUnitQuantityAnomalyYears(context.Context) ([]int32, error)
	ListRoadmapSignalYears(context.Context, string) ([]int32, error)
	ListTradeMethods(context.Context, string) ([]string, error)
	ListRoadmapSignals(context.Context, string, riskindicatorsservice.ListFilter) ([]indicatormodel.RoadmapSignal, int, error)
	ListSeasonalYearEndSpikes(context.Context, riskindicatorsservice.ListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int, *time.Time, error)
	ListDuplicatePlanCosts(context.Context, riskindicatorsservice.ListFilter) ([]indicatormodel.DuplicatePlanCost, int, *time.Time, error)
	ListUnitQuantityAnomalies(context.Context, riskindicatorsservice.ListFilter) ([]indicatormodel.UnitQuantityAnomaly, int, *time.Time, error)
	GetUnitQuantityAnomalyComparison(context.Context, int64, int32, int32, []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int, error)
}

type Implementation struct {
	svc riskIndicatorsService
}
