package argus

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	duplicateplancostsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/duplicate_plan_costs"
	riskindicatorsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/risk_indicators"
	roadmapsignalsservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/roadmap_signals"
	seasonalyearendspikeservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/seasonal_year_end_spike"
	unitquantityanomaliesservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/unit_quantity_anomalies"
)

// riskIndicatorModules are the nine indicators served through the shared
// risk-indicators repository. Each is routed on its own; its module name is
// its indicator key.
var riskIndicatorModules = []string{
	indicatormodel.KeySeasonalYearEndSpike,
	indicatormodel.KeyDuplicatePlanCosts,
	indicatormodel.KeyUnitQuantityAnomalies,
	indicatormodel.KeyDirectAwardConcentration,
	indicatormodel.KeyRepeatedNeed,
	indicatormodel.KeyMultiSupplierFragmentation,
	indicatormodel.KeyPaymentWithoutAct,
	indicatormodel.KeySharedSupplierContacts,
	indicatormodel.KeyAnomalousPrepayment,
}

// RiskIndicatorsRepository is everything the risk-indicator services and the
// Excel export read from the shared repository.
type RiskIndicatorsRepository interface {
	riskindicatorsservice.Repository
	seasonalyearendspikeservice.Repository
	duplicateplancostsservice.Repository
	unitquantityanomaliesservice.Repository
	roadmapsignalsservice.Repository
	ListRoadmapExport(context.Context, string, indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapExportRow, error)
}

// riskIndicatorsRouted sends the reads of routed indicators, their
// last-updated time included, to Argus and everything else to PostgreSQL:
// the reads of indicators that are not routed, access checks, and every
// computation.
type riskIndicatorsRouted struct {
	RiskIndicatorsRepository
	routed    map[string]bool
	roadmap   *argusadapter.RoadmapSignalReads
	seasonal  *argusadapter.SeasonalYearEndSpikeReads
	duplicate *argusadapter.DuplicatePlanCostsReads
	unit      *argusadapter.UnitQuantityAnomaliesReads
}

// RiskIndicatorsRepositoryFor returns the repository the risk-indicator
// services read through: postgres itself when none of the nine is routed.
func RiskIndicatorsRepositoryFor(
	cfg *config.Config,
	client *argusadapter.Client,
	postgres RiskIndicatorsRepository,
) RiskIndicatorsRepository {
	routedModules := make(map[string]bool)
	for _, module := range riskIndicatorModules {
		if routed(cfg, client, module) {
			routedModules[module] = true
		}
	}
	if len(routedModules) == 0 {
		return postgres
	}
	return riskIndicatorsRouted{
		RiskIndicatorsRepository: postgres,
		routed:                   routedModules,
		roadmap:                  client.RoadmapSignalReads(),
		seasonal:                 client.SeasonalYearEndSpikeReads(),
		duplicate:                client.DuplicatePlanCostsReads(),
		unit:                     client.UnitQuantityAnomaliesReads(),
	}
}

func (r riskIndicatorsRouted) ListSeasonal(
	ctx context.Context,
	filter indicatormodel.RiskListFilter,
) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error) {
	if r.routed[indicatormodel.KeySeasonalYearEndSpike] {
		return r.seasonal.ListSeasonal(ctx, filter)
	}
	return r.RiskIndicatorsRepository.ListSeasonal(ctx, filter)
}

func (r riskIndicatorsRouted) ListDuplicate(
	ctx context.Context,
	filter indicatormodel.RiskListFilter,
) ([]indicatormodel.DuplicatePlanCost, int64, error) {
	if r.routed[indicatormodel.KeyDuplicatePlanCosts] {
		return r.duplicate.ListDuplicate(ctx, filter)
	}
	return r.RiskIndicatorsRepository.ListDuplicate(ctx, filter)
}

func (r riskIndicatorsRouted) ListUnitQuantity(
	ctx context.Context,
	filter indicatormodel.RiskListFilter,
) ([]indicatormodel.UnitQuantityAnomaly, int64, error) {
	if r.routed[indicatormodel.KeyUnitQuantityAnomalies] {
		return r.unit.ListUnitQuantity(ctx, filter)
	}
	return r.RiskIndicatorsRepository.ListUnitQuantity(ctx, filter)
}

func (r riskIndicatorsRouted) GetUnitQuantityComparison(
	ctx context.Context,
	anomalyID int64,
	page, limit int32,
	regionIDs []int32,
) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error) {
	if r.routed[indicatormodel.KeyUnitQuantityAnomalies] {
		return r.unit.GetUnitQuantityComparison(ctx, anomalyID, page, limit, regionIDs)
	}
	return r.RiskIndicatorsRepository.GetUnitQuantityComparison(ctx, anomalyID, page, limit, regionIDs)
}

func (r riskIndicatorsRouted) ListRoadmapSignals(
	ctx context.Context,
	indicator string,
	filter indicatormodel.RiskListFilter,
) ([]indicatormodel.RoadmapSignal, int64, error) {
	if r.routed[indicator] {
		return r.roadmap.ListRoadmapSignals(ctx, indicator, filter)
	}
	return r.RiskIndicatorsRepository.ListRoadmapSignals(ctx, indicator, filter)
}

func (r riskIndicatorsRouted) ListRoadmapExport(
	ctx context.Context,
	indicator string,
	filter indicatormodel.RiskListFilter,
) ([]indicatormodel.RoadmapExportRow, error) {
	if r.routed[indicator] {
		return r.roadmap.ListRoadmapExport(ctx, indicator, filter)
	}
	return r.RiskIndicatorsRepository.ListRoadmapExport(ctx, indicator, filter)
}

func (r riskIndicatorsRouted) ListYears(ctx context.Context, indicator string) ([]int32, error) {
	if !r.routed[indicator] {
		return r.RiskIndicatorsRepository.ListYears(ctx, indicator)
	}
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		return r.seasonal.ListYears(ctx, indicator)
	case indicatormodel.KeyDuplicatePlanCosts:
		return r.duplicate.ListYears(ctx, indicator)
	case indicatormodel.KeyUnitQuantityAnomalies:
		return r.unit.ListYears(ctx, indicator)
	default:
		return r.roadmap.ListYears(ctx, indicator)
	}
}

// ListTradeMethods is served by Argus for the three indicators whose rows
// carry a trade method. A roadmap signal has none to offer, in PostgreSQL as
// here, so a routed one lists none without asking PostgreSQL.
func (r riskIndicatorsRouted) ListTradeMethods(ctx context.Context, indicator string) ([]string, error) {
	if !r.routed[indicator] {
		return r.RiskIndicatorsRepository.ListTradeMethods(ctx, indicator)
	}
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		return r.seasonal.ListTradeMethods(ctx, indicator)
	case indicatormodel.KeyDuplicatePlanCosts:
		return r.duplicate.ListTradeMethods(ctx, indicator)
	case indicatormodel.KeyUnitQuantityAnomalies:
		return r.unit.ListTradeMethods(ctx, indicator)
	default:
		return []string{}, nil
	}
}

// LastUpdated is the publish time of the build serving a routed indicator,
// which is what its list shows. A PostgreSQL computation of a routed
// indicator therefore reports the build's time too: its own rows are not
// what readers see.
func (r riskIndicatorsRouted) LastUpdated(ctx context.Context, indicator string) (*time.Time, error) {
	if !r.routed[indicator] {
		return r.RiskIndicatorsRepository.LastUpdated(ctx, indicator)
	}
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		return r.seasonal.LastUpdated(ctx, indicator)
	case indicatormodel.KeyDuplicatePlanCosts:
		return r.duplicate.LastUpdated(ctx, indicator)
	case indicatormodel.KeyUnitQuantityAnomalies:
		return r.unit.LastUpdated(ctx, indicator)
	default:
		return r.roadmap.LastUpdated(ctx, indicator)
	}
}
