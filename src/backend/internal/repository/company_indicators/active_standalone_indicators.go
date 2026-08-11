package companyindicators

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

const (
	seasonalYearEndSpikeKey       = "seasonal_year_end_spike"
	duplicatePlanCostsKey         = "duplicate_plan_costs"
	unitQuantityAnomaliesKey      = "unit_quantity_anomalies"
	directAwardConcentrationKey   = "direct_award_concentration"
	repeatedNeedKey               = "repeated_need"
	multiSupplierFragmentationKey = "multi_supplier_fragmentation"
	paymentWithoutActKey          = "payment_without_act"
	sharedSupplierContactsKey     = "shared_supplier_contacts"
	anomalousPrepaymentKey        = "anomalous_prepayment"
)

func (r *Repository) getActiveStandaloneIndicatorCounts(
	ctx context.Context,
	bin string,
) (companyIndicatorCountsRow, map[int32]companyIndicatorCountsRow, error) {
	const op = "company_indicators.Repository.getActiveStandaloneIndicatorCounts"

	accessibleIndicators := []string{}
	roles, ok := context_info.GetRoles(ctx)
	if ok && roles.IsAdmin() {
		accessible, err := r.accessibleAdminGatedIndicators(ctx)
		if err != nil {
			return companyIndicatorCountsRow{}, nil, fmt.Errorf("%s: access flags: %w", op, err)
		}
		for _, indicator := range []string{
			seasonalYearEndSpikeKey, duplicatePlanCostsKey, unitQuantityAnomaliesKey,
			directAwardConcentrationKey, repeatedNeedKey, multiSupplierFragmentationKey,
			paymentWithoutActKey, sharedSupplierContactsKey, anomalousPrepaymentKey,
		} {
			if accessible[indicator] {
				accessibleIndicators = append(accessibleIndicators, indicator)
			}
		}
	}
	rows, err := r.queries.ListActiveStandaloneIndicatorCounts(
		ctx,
		db.ListActiveStandaloneIndicatorCountsParams{
			SeasonalIndicator:     seasonalYearEndSpikeKey,
			DuplicateIndicator:    duplicatePlanCostsKey,
			UnitQuantityIndicator: unitQuantityAnomaliesKey,
			Bin:                   bin,
			AccessibleIndicators:  accessibleIndicators,
		},
	)
	if err != nil {
		return companyIndicatorCountsRow{}, nil, fmt.Errorf("%s: query: %w", op, err)
	}

	aggregate := companyIndicatorCountsRow{}
	yearly := make(map[int32]companyIndicatorCountsRow)
	for _, result := range rows {
		addActiveStandaloneCount(&aggregate, result.Indicator, result.Count)
		row := yearly[result.Year]
		row.Year = result.Year
		addActiveStandaloneCount(&row, result.Indicator, result.Count)
		yearly[result.Year] = row
	}
	return aggregate, yearly, nil
}

func addActiveStandaloneCount(row *companyIndicatorCountsRow, indicator string, count int32) {
	switch indicator {
	case seasonalYearEndSpikeKey:
		row.SeasonalYearEndSpike += count
	case duplicatePlanCostsKey:
		row.DuplicatePlanCosts += count
	case unitQuantityAnomaliesKey:
		row.UnitQuantityAnomalies += count
	case directAwardConcentrationKey:
		row.DirectAwardConcentration += count
	case repeatedNeedKey:
		row.RepeatedNeed += count
	case multiSupplierFragmentationKey:
		row.MultiSupplierFragmentation += count
	case paymentWithoutActKey:
		row.PaymentWithoutAct += count
	case sharedSupplierContactsKey:
		row.SharedSupplierContacts += count
	case anomalousPrepaymentKey:
		row.AnomalousPrepayment += count
	default:
		return
	}
	row.TotalCount += count
}

func (r *Repository) getSeasonalYearEndSpikeAppearances(
	ctx context.Context, bin string, year int32, limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	return r.getActiveStandaloneAppearances(ctx, bin, year, limit, offset,
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE)
}

func (r *Repository) getDuplicatePlanCostsAppearances(
	ctx context.Context, bin string, year int32, limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	return r.getActiveStandaloneAppearances(ctx, bin, year, limit, offset,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS)
}

func (r *Repository) getUnitQuantityAnomaliesAppearances(
	ctx context.Context, bin string, year int32, limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	return r.getActiveStandaloneAppearances(ctx, bin, year, limit, offset,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES)
}

func (r *Repository) getRoadmapAppearances(ctx context.Context, bin string, year int32,
	limit, offset uint64, indicator pbshared.SortIndicator,
) ([]company_indicators.IndicatorAppearance, error) {
	rows, err := r.queries.ListRoadmapCompanyAppearances(ctx, db.ListRoadmapCompanyAppearancesParams{
		Indicator: adminGatedIndicatorKey(indicator), Bin: bin, Year: year,
		LimitCount: int64(limit), OffsetCount: int64(offset),
	})
	if err != nil {
		return nil, fmt.Errorf("list roadmap company appearances: %w", err)
	}
	items := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterparty := companyRoleAndCounterparty(bin, row.CustomerBin, row.SupplierBin)
		items = append(items, company_indicators.IndicatorAppearance{ID: row.ID,
			IndicatorType: indicator, Role: role, CounterpartyBIN: counterparty,
			Year: row.Year, CreatedAt: row.CalculatedAt})
	}
	return items, nil
}

func (r *Repository) getDirectAwardConcentrationAppearances(ctx context.Context, bin string, year int32, limit, offset uint64) ([]company_indicators.IndicatorAppearance, error) {
	return r.getRoadmapAppearances(ctx, bin, year, limit, offset, pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION)
}
func (r *Repository) getRepeatedNeedAppearances(ctx context.Context, bin string, year int32, limit, offset uint64) ([]company_indicators.IndicatorAppearance, error) {
	return r.getRoadmapAppearances(ctx, bin, year, limit, offset, pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED)
}
func (r *Repository) getMultiSupplierFragmentationAppearances(ctx context.Context, bin string, year int32, limit, offset uint64) ([]company_indicators.IndicatorAppearance, error) {
	return r.getRoadmapAppearances(ctx, bin, year, limit, offset, pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION)
}
func (r *Repository) getPaymentWithoutActAppearances(ctx context.Context, bin string, year int32, limit, offset uint64) ([]company_indicators.IndicatorAppearance, error) {
	return r.getRoadmapAppearances(ctx, bin, year, limit, offset, pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT)
}
func (r *Repository) getSharedSupplierContactsAppearances(ctx context.Context, bin string, year int32, limit, offset uint64) ([]company_indicators.IndicatorAppearance, error) {
	return r.getRoadmapAppearances(ctx, bin, year, limit, offset, pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS)
}
func (r *Repository) getAnomalousPrepaymentAppearances(ctx context.Context, bin string, year int32, limit, offset uint64) ([]company_indicators.IndicatorAppearance, error) {
	return r.getRoadmapAppearances(ctx, bin, year, limit, offset, pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT)
}

func (r *Repository) getActiveStandaloneAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
	indicator pbshared.SortIndicator,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getActiveStandaloneAppearances"
	params := db.ListSeasonalYearEndSpikeAppearancesParams{
		Bin: bin, Year: year,
		LimitCount: int64(limit), OffsetCount: int64(offset),
	}
	rows := make([]activeStandaloneAppearanceRow, 0)

	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		result, err := r.queries.ListSeasonalYearEndSpikeAppearances(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("%s: seasonal: %w", op, err)
		}
		for _, row := range result {
			rows = append(
				rows,
				activeStandaloneAppearanceRow{
					row.ID,
					row.CustomerBin,
					row.SupplierBin,
					row.Year,
					row.CalculatedAt,
				},
			)
		}
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		result, err := r.queries.ListDuplicatePlanCostsAppearances(
			ctx,
			db.ListDuplicatePlanCostsAppearancesParams(params),
		)
		if err != nil {
			return nil, fmt.Errorf("%s: duplicate: %w", op, err)
		}
		for _, row := range result {
			rows = append(
				rows,
				activeStandaloneAppearanceRow{
					row.ID,
					row.CustomerBin,
					row.SupplierBin,
					row.Year,
					row.CalculatedAt,
				},
			)
		}
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		result, err := r.queries.ListUnitQuantityAnomalyAppearances(
			ctx,
			db.ListUnitQuantityAnomalyAppearancesParams(params),
		)
		if err != nil {
			return nil, fmt.Errorf("%s: unit quantity: %w", op, err)
		}
		for _, row := range result {
			rows = append(
				rows,
				activeStandaloneAppearanceRow{
					row.ID,
					row.CustomerBin,
					row.SupplierBin,
					row.Year,
					row.CalculatedAt,
				},
			)
		}
	default:
		return nil, fmt.Errorf("%s: unsupported indicator %s", op, indicator.String())
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterpartyBin := companyRoleAndCounterparty(bin, row.customerBin, row.supplierBin)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID: row.id, IndicatorType: indicator, Role: role, CounterpartyBIN: counterpartyBin,
			Year: row.year, CreatedAt: row.calculatedAt,
		})
	}
	return appearances, nil
}

type activeStandaloneAppearanceRow struct {
	id           int64
	customerBin  string
	supplierBin  string
	year         int32
	calculatedAt string
}
