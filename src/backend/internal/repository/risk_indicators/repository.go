package riskindicators

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	duplicateplancosts "github.com/QaraLabs/adalqarau/src/backend/internal/repository/duplicate_plan_costs"
	roadmapsignals "github.com/QaraLabs/adalqarau/src/backend/internal/repository/roadmap_signals"
	seasonalyearendspike "github.com/QaraLabs/adalqarau/src/backend/internal/repository/seasonal_year_end_spike"
	unitquantityanomalies "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unit_quantity_anomalies"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

type Repository struct {
	queries   Queries
	seasonal  *seasonalyearendspike.Repository
	duplicate *duplicateplancosts.Repository
	unit      *unitquantityanomalies.Repository
	roadmap   *roadmapsignals.Repository
}

func NewRepository(queries Queries) *Repository {
	return &Repository{
		queries: queries, seasonal: seasonalyearendspike.NewRepository(queries),
		duplicate: duplicateplancosts.NewRepository(queries),
		unit:      unitquantityanomalies.NewRepository(queries),
		roadmap:   roadmapsignals.NewRepository(queries),
	}
}

func (r *Repository) CanAccess(ctx context.Context, roleIDs []int32, indicator string) (bool, error) {
	allowed, err := r.queries.CanAccessIndicator(ctx, db.CanAccessIndicatorParams{RoleIds: roleIDs, Indicator: indicator})
	if err != nil {
		return false, fmt.Errorf("check indicator access: %w", err)
	}
	return allowed, nil
}

func (r *Repository) CheckAccessFlags(ctx context.Context, roleIDs []int32) ([]indicatormodel.AccessFlag, error) {
	rows, err := r.queries.CheckIndicatorAccessFlags(ctx, roleIDs)
	if err != nil {
		return nil, fmt.Errorf("check indicator access flags: %w", err)
	}
	flags := make([]indicatormodel.AccessFlag, 0, len(rows))
	for _, row := range rows {
		flags = append(flags, indicatormodel.AccessFlag{
			Indicator: row.Indicator, Enabled: row.Enabled, AllowedRoleIDs: row.AllowedRoleIds,
			Description: row.Description, UpdatedAt: sqlcutil.TimestamptzPtr(row.UpdatedAt),
			Accessible: row.Accessible,
		})
	}
	return flags, nil
}

func (r *Repository) ListYears(ctx context.Context, indicator string) ([]int32, error) {
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		return r.seasonal.ListYears(ctx)
	case indicatormodel.KeyDuplicatePlanCosts:
		return r.duplicate.ListYears(ctx)
	case indicatormodel.KeyUnitQuantityAnomalies:
		return r.unit.ListYears(ctx)
	case indicatormodel.KeyDirectAwardConcentration, indicatormodel.KeyRepeatedNeed,
		indicatormodel.KeyMultiSupplierFragmentation, indicatormodel.KeyPaymentWithoutAct,
		indicatormodel.KeySharedSupplierContacts, indicatormodel.KeyAnomalousPrepayment:
		return r.roadmap.ListYears(ctx, indicator)
	default:
		return nil, fmt.Errorf("unsupported risk indicator %q", indicator)
	}
}

func (r *Repository) ListTradeMethods(ctx context.Context, indicator string) ([]string, error) {
	methods, err := r.queries.ListRiskIndicatorTradeMethods(ctx, indicator)
	if err != nil {
		return nil, fmt.Errorf("list %s trade methods: %w", indicator, err)
	}
	return methods, nil
}

func (r *Repository) ListSeasonal(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.SeasonalYearEndSpikeRecord, int64, error) {
	return r.seasonal.List(ctx, f)
}

func (r *Repository) ListDuplicate(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.DuplicatePlanCost, int64, error) {
	return r.duplicate.List(ctx, f)
}

func (r *Repository) ListUnitQuantity(ctx context.Context, f indicatormodel.RiskListFilter) ([]indicatormodel.UnitQuantityAnomaly, int64, error) {
	return r.unit.List(ctx, f)
}

func (r *Repository) GetUnitQuantityComparison(ctx context.Context, anomalyID int64, page, limit int32, regionIDs []int32) (indicatormodel.UnitQuantityAnomaly, []indicatormodel.UnitQuantityComparisonPosition, int64, error) {
	return r.unit.GetComparison(ctx, anomalyID, page, limit, regionIDs)
}

func (r *Repository) ListRoadmapSignals(ctx context.Context, indicator string, f indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapSignal, int64, error) {
	return r.roadmap.List(ctx, indicator, f)
}

func (r *Repository) ListRoadmapExport(ctx context.Context, indicator string, f indicatormodel.RiskListFilter) ([]indicatormodel.RoadmapExportRow, error) {
	return r.roadmap.ListExport(ctx, indicator, f)
}

func (r *Repository) ProcessSeasonal(ctx context.Context, input indicatormodel.SeasonalProcessInput) (int32, error) {
	return r.seasonal.Process(ctx, input)
}

func (r *Repository) ProcessDuplicate(ctx context.Context, minimum int32) (int32, error) {
	return r.duplicate.Process(ctx, minimum)
}

func (r *Repository) ProcessUnitQuantity(ctx context.Context, input indicatormodel.UnitQuantityProcessInput) (int32, error) {
	return r.unit.Process(ctx, input)
}

func (r *Repository) ProcessDirectAwardConcentration(ctx context.Context) (int32, error) {
	return r.roadmap.ProcessDirectAwardConcentration(ctx)
}

func (r *Repository) ProcessRepeatedNeeds(ctx context.Context) (int32, error) {
	return r.roadmap.ProcessRepeatedNeeds(ctx)
}

func (r *Repository) ProcessMultiSupplierFragmentation(ctx context.Context, input indicatormodel.MultiSupplierFragmentationProcessInput) (int32, error) {
	return r.roadmap.ProcessMultiSupplierFragmentation(ctx, input)
}

func (r *Repository) ProcessPaymentWithoutAct(ctx context.Context, input indicatormodel.PaymentWithoutActProcessInput) (int32, error) {
	return r.roadmap.ProcessPaymentWithoutAct(ctx, input)
}

func (r *Repository) ProcessSharedSupplierContacts(ctx context.Context) (int32, error) {
	return r.roadmap.ProcessSharedSupplierContacts(ctx)
}

func (r *Repository) ProcessAnomalousPrepayments(ctx context.Context, input indicatormodel.AnomalousPrepaymentProcessInput) (int32, error) {
	return r.roadmap.ProcessAnomalousPrepayments(ctx, input)
}

func (r *Repository) LastUpdated(ctx context.Context, indicator string) (*time.Time, error) {
	switch indicator {
	case indicatormodel.KeySeasonalYearEndSpike:
		return r.seasonal.LastUpdated(ctx)
	case indicatormodel.KeyDuplicatePlanCosts:
		return r.duplicate.LastUpdated(ctx)
	case indicatormodel.KeyUnitQuantityAnomalies:
		return r.unit.LastUpdated(ctx)
	default:
		return r.roadmap.LastUpdated(ctx, indicator)
	}
}
