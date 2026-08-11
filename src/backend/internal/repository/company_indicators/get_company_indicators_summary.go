package companyindicators

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/jackc/pgx/v5"
)

type companyIndicatorCountsRow struct {
	Year                       int32
	ContractSumIncrease        int32
	PartnershipIntensity       int32
	AcceleratedPayments        int32
	SuperDumping               int32
	MinimalDumping             int32
	JointBidders               int32
	JointBiddersPairs          int32
	JointBiddersTriples        int32
	AnomalousPrices            int32
	ContractFragmentation      int32
	SeasonalYearEndSpike       int32
	DuplicatePlanCosts         int32
	UnitQuantityAnomalies      int32
	DirectAwardConcentration   int32
	RepeatedNeed               int32
	MultiSupplierFragmentation int32
	PaymentWithoutAct          int32
	SharedSupplierContacts     int32
	AnomalousPrepayment        int32
	TotalCount                 int32
}

func (r *Repository) GetCompanyIndicatorsSummary(
	ctx context.Context,
	bin string,
	year int32,
) (*company_indicators.IndicatorSummary, error) {
	const op = "company_indicators.Repository.GetCompanyIndicatorsSummary"

	roles, hasRoles := context_info.GetRoles(ctx)
	isAdmin := hasRoles && roles.IsAdmin()
	cacheKey := companyIndicatorsSummaryCacheKey(bin, year, isAdmin)
	if !isAdmin {
		if summary := r.cachedCompanyIndicatorsSummary(cacheKey); summary != nil {
			return summary, nil
		}
	}

	aggregate, err := r.getCompanyIndicatorAggregateCounts(ctx, bin)
	if err != nil {
		return nil, fmt.Errorf("%s: aggregate cache: %w", op, err)
	}

	yearly, err := r.getCompanyIndicatorYearlyCounts(ctx, bin)
	if err != nil {
		return nil, fmt.Errorf("%s: yearly cache: %w", op, err)
	}

	_, activeYearly, err := r.getActiveStandaloneIndicatorCounts(ctx, bin)
	if err != nil {
		return nil, fmt.Errorf("%s: active standalone counts: %w", op, err)
	}
	yearly = mergeActiveStandaloneYearlyCounts(yearly, activeYearly)
	if !isAdmin {
		stripAdminOnlyCompanyIndicatorCounts(&aggregate)
		for index := range yearly {
			stripAdminOnlyCompanyIndicatorCounts(&yearly[index])
		}
	} else {
		accessible, accessErr := r.AccessibleAdminGatedIndicators(ctx)
		if accessErr != nil {
			return nil, fmt.Errorf("%s: access flags: %w", op, accessErr)
		}
		stripDisabledCompanyIndicatorCounts(&aggregate, accessible)
		for index := range yearly {
			stripDisabledCompanyIndicatorCounts(&yearly[index], accessible)
		}
	}

	selected := companyIndicatorCountsRow{}
	if year != 0 {
		for _, row := range yearly {
			if row.Year == year {
				selected = row
				break
			}
		}
	}

	counts := aggregate
	if year != 0 {
		counts = selected
	}

	legacyYearly := selected
	if year == 0 {
		legacyYearly = sumCompanyIndicatorRows(yearly)
	}

	summary := &company_indicators.IndicatorSummary{
		TotalCount:                          counts.TotalCount,
		SelectedYearCount:                   selected.TotalCount,
		DumpingContractsCount:               counts.SuperDumping,
		MinimalDumpingContractsCount:        counts.MinimalDumping,
		ContractDiffCount:                   counts.ContractSumIncrease,
		ContractFragmentationCount:          counts.ContractFragmentation,
		CustomerSupplierPairCount:           counts.PartnershipIntensity,
		ProblematicContractsCount:           counts.AcceleratedPayments,
		FrequentCobiddersCount:              counts.JointBidders,
		AnomalousPricesCount:                counts.AnomalousPrices,
		SeasonalYearEndSpikeCount:           counts.SeasonalYearEndSpike,
		DuplicatePlanCostsCount:             counts.DuplicatePlanCosts,
		UnitQuantityAnomaliesCount:          counts.UnitQuantityAnomalies,
		CustomerSupplierPairYearlyCount:     legacyYearly.PartnershipIntensity,
		FrequentCobiddersPairsCount:         counts.JointBiddersPairs,
		FrequentCobiddersTriplesCount:       counts.JointBiddersTriples,
		FrequentCobiddersPairsYearlyCount:   legacyYearly.JointBiddersPairs,
		FrequentCobiddersTriplesYearlyCount: legacyYearly.JointBiddersTriples,
		IndicatorStats: buildIndicatorSummaryStats(
			aggregate,
			selected,
			yearly,
		),
	}
	if !isAdmin {
		r.setCompanyIndicatorsSummaryCache(cacheKey, summary)
	}

	return summary, nil
}

func stripDisabledCompanyIndicatorCounts(
	row *companyIndicatorCountsRow,
	accessible map[pbshared.SortIndicator]bool,
) {
	for _, indicator := range reportAdminGatedIndicators() {
		if accessible[indicator] {
			continue
		}
		switch indicator {
		case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
			row.TotalCount -= row.SeasonalYearEndSpike
			row.SeasonalYearEndSpike = 0
		case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
			row.TotalCount -= row.DuplicatePlanCosts
			row.DuplicatePlanCosts = 0
		case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
			row.TotalCount -= row.UnitQuantityAnomalies
			row.UnitQuantityAnomalies = 0
		case pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION:
			row.TotalCount -= row.DirectAwardConcentration
			row.DirectAwardConcentration = 0
		case pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED:
			row.TotalCount -= row.RepeatedNeed
			row.RepeatedNeed = 0
		case pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION:
			row.TotalCount -= row.MultiSupplierFragmentation
			row.MultiSupplierFragmentation = 0
		case pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT:
			row.TotalCount -= row.PaymentWithoutAct
			row.PaymentWithoutAct = 0
		case pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS:
			row.TotalCount -= row.SharedSupplierContacts
			row.SharedSupplierContacts = 0
		case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT:
			row.TotalCount -= row.AnomalousPrepayment
			row.AnomalousPrepayment = 0
		default:
		}
	}
}

func companyIndicatorsSummaryCacheKey(
	bin string,
	year int32,
	isAdmin bool,
) string {
	return fmt.Sprintf("%s:%d:%t", bin, year, isAdmin)
}

func stripAdminOnlyCompanyIndicatorCounts(row *companyIndicatorCountsRow) {
	protected := row.SeasonalYearEndSpike + row.DuplicatePlanCosts +
		row.UnitQuantityAnomalies + row.DirectAwardConcentration + row.RepeatedNeed +
		row.MultiSupplierFragmentation + row.PaymentWithoutAct +
		row.SharedSupplierContacts + row.AnomalousPrepayment
	row.TotalCount -= protected
	row.SeasonalYearEndSpike = 0
	row.DuplicatePlanCosts = 0
	row.UnitQuantityAnomalies = 0
	row.DirectAwardConcentration = 0
	row.RepeatedNeed = 0
	row.MultiSupplierFragmentation = 0
	row.PaymentWithoutAct = 0
	row.SharedSupplierContacts = 0
	row.AnomalousPrepayment = 0
}

func (r *Repository) cachedCompanyIndicatorsSummary(
	key string,
) *company_indicators.IndicatorSummary {
	r.summaryCacheMu.RLock()
	cached, ok := r.summaryCache[key]
	r.summaryCacheMu.RUnlock()
	if !ok || time.Now().After(cached.expiresAt) {
		return nil
	}

	return cached.summary
}

func (r *Repository) setCompanyIndicatorsSummaryCache(
	key string,
	summary *company_indicators.IndicatorSummary,
) {
	r.summaryCacheMu.Lock()
	if r.summaryCache == nil {
		r.summaryCache = make(map[string]cachedIndicatorSummary)
	}
	r.summaryCache[key] = cachedIndicatorSummary{
		summary:   summary,
		expiresAt: time.Now().Add(indicatorSummaryCacheTTL),
	}
	r.summaryCacheMu.Unlock()
}

func (r *Repository) getCompanyIndicatorAggregateCounts(
	ctx context.Context,
	bin string,
) (companyIndicatorCountsRow, error) {
	row, err := r.queries.GetCompanyIndicatorAggregateCounts(ctx, bin)
	if errors.Is(err, pgx.ErrNoRows) {
		return companyIndicatorCountsRow{}, nil
	}
	if err != nil {
		return companyIndicatorCountsRow{}, err
	}

	return companyIndicatorCountsRowFromAggregate(row), nil
}

func (r *Repository) getCompanyIndicatorYearlyCounts(
	ctx context.Context,
	bin string,
) ([]companyIndicatorCountsRow, error) {
	rows, err := r.queries.ListCompanyIndicatorYearlyCounts(ctx, bin)
	if err != nil {
		return nil, err
	}

	counts := make([]companyIndicatorCountsRow, 0, len(rows))
	for _, row := range rows {
		counts = append(counts, companyIndicatorCountsRowFromYearly(row))
	}

	return counts, nil
}

func companyIndicatorCountsRowFromAggregate(
	row db.GetCompanyIndicatorAggregateCountsRow,
) companyIndicatorCountsRow {
	return companyIndicatorCountsRow{
		ContractSumIncrease:        row.ContractSumIncrease,
		PartnershipIntensity:       row.PartnershipIntensity,
		AcceleratedPayments:        row.AcceleratedPayments,
		SuperDumping:               row.SuperDumping,
		MinimalDumping:             row.MinimalDumping,
		JointBidders:               row.JointBidders,
		JointBiddersPairs:          row.JointBiddersPairs,
		JointBiddersTriples:        row.JointBiddersTriples,
		AnomalousPrices:            row.AnomalousPrices,
		ContractFragmentation:      row.ContractFragmentation,
		SeasonalYearEndSpike:       row.SeasonalYearEndSpike,
		DuplicatePlanCosts:         row.DuplicatePlanCosts,
		UnitQuantityAnomalies:      row.UnitQuantityAnomalies,
		DirectAwardConcentration:   row.DirectAwardConcentration,
		RepeatedNeed:               row.RepeatedNeed,
		MultiSupplierFragmentation: row.MultiSupplierFragmentation,
		PaymentWithoutAct:          row.PaymentWithoutAct,
		SharedSupplierContacts:     row.SharedSupplierContacts,
		AnomalousPrepayment:        row.AnomalousPrepayment,
		TotalCount:                 row.TotalCount,
	}
}

func companyIndicatorCountsRowFromYearly(
	row db.ListCompanyIndicatorYearlyCountsRow,
) companyIndicatorCountsRow {
	return companyIndicatorCountsRow{
		Year:                  row.Year,
		ContractSumIncrease:   row.ContractSumIncrease,
		PartnershipIntensity:  row.PartnershipIntensity,
		AcceleratedPayments:   row.AcceleratedPayments,
		SuperDumping:          row.SuperDumping,
		MinimalDumping:        row.MinimalDumping,
		JointBidders:          row.JointBidders,
		JointBiddersPairs:     row.JointBiddersPairs,
		JointBiddersTriples:   row.JointBiddersTriples,
		AnomalousPrices:       row.AnomalousPrices,
		ContractFragmentation: row.ContractFragmentation,
		TotalCount:            row.TotalCount,
	}
}

func sumCompanyIndicatorRows(rows []companyIndicatorCountsRow) companyIndicatorCountsRow {
	total := companyIndicatorCountsRow{}
	for _, row := range rows {
		total.ContractSumIncrease += row.ContractSumIncrease
		total.PartnershipIntensity += row.PartnershipIntensity
		total.AcceleratedPayments += row.AcceleratedPayments
		total.SuperDumping += row.SuperDumping
		total.MinimalDumping += row.MinimalDumping
		total.JointBidders += row.JointBidders
		total.JointBiddersPairs += row.JointBiddersPairs
		total.JointBiddersTriples += row.JointBiddersTriples
		total.AnomalousPrices += row.AnomalousPrices
		total.ContractFragmentation += row.ContractFragmentation
		total.SeasonalYearEndSpike += row.SeasonalYearEndSpike
		total.DuplicatePlanCosts += row.DuplicatePlanCosts
		total.UnitQuantityAnomalies += row.UnitQuantityAnomalies
		total.TotalCount += row.TotalCount
	}
	return total
}

func buildIndicatorSummaryStats(
	aggregate companyIndicatorCountsRow,
	selected companyIndicatorCountsRow,
	yearly []companyIndicatorCountsRow,
) []company_indicators.IndicatorSummaryStat {
	return []company_indicators.IndicatorSummaryStat{
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			aggregate.ContractSumIncrease,
			selected.ContractSumIncrease,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.ContractSumIncrease },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
			aggregate.PartnershipIntensity,
			selected.PartnershipIntensity,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.PartnershipIntensity },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			aggregate.AcceleratedPayments,
			selected.AcceleratedPayments,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.AcceleratedPayments },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			aggregate.SuperDumping,
			selected.SuperDumping,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.SuperDumping },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
			aggregate.MinimalDumping,
			selected.MinimalDumping,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.MinimalDumping },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
			aggregate.JointBidders,
			selected.JointBidders,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.JointBidders },
			[]company_indicators.IndicatorSummaryBreakdown{
				buildIndicatorSummaryBreakdown(
					"pairs",
					"Пары",
					aggregate.JointBiddersPairs,
					selected.JointBiddersPairs,
					yearly,
					func(row companyIndicatorCountsRow) int32 { return row.JointBiddersPairs },
				),
				buildIndicatorSummaryBreakdown(
					"triples",
					"Тройки",
					aggregate.JointBiddersTriples,
					selected.JointBiddersTriples,
					yearly,
					func(row companyIndicatorCountsRow) int32 { return row.JointBiddersTriples },
				),
			},
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			aggregate.AnomalousPrices,
			selected.AnomalousPrices,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.AnomalousPrices },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
			aggregate.ContractFragmentation,
			selected.ContractFragmentation,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.ContractFragmentation },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
			aggregate.SeasonalYearEndSpike,
			selected.SeasonalYearEndSpike,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.SeasonalYearEndSpike },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
			aggregate.DuplicatePlanCosts,
			selected.DuplicatePlanCosts,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.DuplicatePlanCosts },
			nil,
		),
		buildIndicatorSummaryStat(
			pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
			aggregate.UnitQuantityAnomalies,
			selected.UnitQuantityAnomalies,
			yearly,
			func(row companyIndicatorCountsRow) int32 { return row.UnitQuantityAnomalies },
			nil,
		),
		buildIndicatorSummaryStat(pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION,
			aggregate.DirectAwardConcentration, selected.DirectAwardConcentration, yearly,
			func(row companyIndicatorCountsRow) int32 { return row.DirectAwardConcentration }, nil),
		buildIndicatorSummaryStat(pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED,
			aggregate.RepeatedNeed, selected.RepeatedNeed, yearly,
			func(row companyIndicatorCountsRow) int32 { return row.RepeatedNeed }, nil),
		buildIndicatorSummaryStat(pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION,
			aggregate.MultiSupplierFragmentation, selected.MultiSupplierFragmentation, yearly,
			func(row companyIndicatorCountsRow) int32 { return row.MultiSupplierFragmentation }, nil),
		buildIndicatorSummaryStat(pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT,
			aggregate.PaymentWithoutAct, selected.PaymentWithoutAct, yearly,
			func(row companyIndicatorCountsRow) int32 { return row.PaymentWithoutAct }, nil),
		buildIndicatorSummaryStat(pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS,
			aggregate.SharedSupplierContacts, selected.SharedSupplierContacts, yearly,
			func(row companyIndicatorCountsRow) int32 { return row.SharedSupplierContacts }, nil),
		buildIndicatorSummaryStat(pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT,
			aggregate.AnomalousPrepayment, selected.AnomalousPrepayment, yearly,
			func(row companyIndicatorCountsRow) int32 { return row.AnomalousPrepayment }, nil),
	}
}

func (r *companyIndicatorCountsRow) addActiveStandalone(
	active companyIndicatorCountsRow,
) {
	r.SeasonalYearEndSpike += active.SeasonalYearEndSpike
	r.DuplicatePlanCosts += active.DuplicatePlanCosts
	r.UnitQuantityAnomalies += active.UnitQuantityAnomalies
	r.TotalCount += active.TotalCount
}

func mergeActiveStandaloneYearlyCounts(
	yearly []companyIndicatorCountsRow,
	activeYearly map[int32]companyIndicatorCountsRow,
) []companyIndicatorCountsRow {
	for year, active := range activeYearly {
		found := false
		for idx := range yearly {
			if yearly[idx].Year != year {
				continue
			}
			yearly[idx].addActiveStandalone(active)
			found = true
			break
		}
		if !found {
			yearly = append(yearly, companyIndicatorCountsRow{Year: year})
			yearly[len(yearly)-1].addActiveStandalone(active)
		}
	}
	sort.Slice(yearly, func(i, j int) bool {
		return yearly[i].Year > yearly[j].Year
	})
	return yearly
}

func buildIndicatorSummaryStat(
	indicator pbshared.SortIndicator,
	totalCount int32,
	selectedYearCount int32,
	yearly []companyIndicatorCountsRow,
	count func(companyIndicatorCountsRow) int32,
	breakdown []company_indicators.IndicatorSummaryBreakdown,
) company_indicators.IndicatorSummaryStat {
	return company_indicators.IndicatorSummaryStat{
		IndicatorType:     indicator,
		TotalCount:        totalCount,
		SelectedYearCount: selectedYearCount,
		YearlyCounts:      buildIndicatorYearCounts(yearly, count),
		Breakdown:         breakdown,
	}
}

func buildIndicatorSummaryBreakdown(
	key string,
	label string,
	totalCount int32,
	selectedYearCount int32,
	yearly []companyIndicatorCountsRow,
	count func(companyIndicatorCountsRow) int32,
) company_indicators.IndicatorSummaryBreakdown {
	return company_indicators.IndicatorSummaryBreakdown{
		Key:               key,
		Label:             label,
		TotalCount:        totalCount,
		SelectedYearCount: selectedYearCount,
		YearlyCounts:      buildIndicatorYearCounts(yearly, count),
	}
}

func buildIndicatorYearCounts(
	yearly []companyIndicatorCountsRow,
	count func(companyIndicatorCountsRow) int32,
) []company_indicators.IndicatorYearCount {
	counts := make([]company_indicators.IndicatorYearCount, 0, len(yearly))
	for _, row := range yearly {
		value := count(row)
		if value == 0 {
			continue
		}
		counts = append(counts, company_indicators.IndicatorYearCount{
			Year:  row.Year,
			Count: value,
		})
	}
	return counts
}
