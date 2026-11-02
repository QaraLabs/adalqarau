package riskindicators

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	riskindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
)

type riskIndicatorsService interface {
	ListSeasonalYearEndSpikeYears(context.Context) ([]int32, error)
	ListDuplicatePlanCostYears(context.Context) ([]int32, error)
	ListUnitQuantityAnomalyYears(context.Context) ([]int32, error)
	ListRoadmapSignalYears(context.Context, string) ([]int32, error)
	ListTradeMethods(context.Context, string) ([]string, error)
	ListRoadmapSignals(context.Context, string, riskindicatorsservice.ListFilter) ([]indicator.RoadmapSignal, int64, error)
	ListSeasonalYearEndSpikes(context.Context, riskindicatorsservice.ListFilter) ([]indicator.SeasonalYearEndSpikeRecord, int64, *time.Time, error)
	ListDuplicatePlanCosts(context.Context, riskindicatorsservice.ListFilter) ([]indicator.DuplicatePlanCost, int64, *time.Time, error)
	ListUnitQuantityAnomalies(context.Context, riskindicatorsservice.ListFilter) ([]indicator.UnitQuantityAnomaly, int64, *time.Time, error)
	GetUnitQuantityAnomalyComparison(context.Context, int64, int32, int32, []int32) (indicator.UnitQuantityAnomaly, []indicator.UnitQuantityComparisonPosition, int64, error)
}

type Implementation struct {
	svc riskIndicatorsService
}
