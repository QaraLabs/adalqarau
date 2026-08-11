package companyindicators

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/sqlcutil"
)

// percentageMultiplier is used to convert fractions (0-1) to percentages (0-100).
const percentageMultiplier = 100

type indicatorFetchFunc func(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error)

type indicatorFetcher struct {
	indicator pbshared.SortIndicator
	label     string
	fetch     indicatorFetchFunc
}

// GetCompanyIndicators retrieves all appearances of a company across all indicators.
func (r *Repository) GetCompanyIndicators(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType *pbshared.SortIndicator,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.GetCompanyIndicators"

	if indicatorType != nil &&
		*indicatorType != pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED &&
		*indicatorType != pbshared.SortIndicator_SORT_INDICATOR_ALL {
		appearances, err := r.getCompanyIndicatorsByType(
			ctx,
			bin,
			year,
			*indicatorType,
			limit,
			offset,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		return appearances, nil
	}

	appearances, err := r.getCompanyIndicatorsAll(ctx, bin, year, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return appearances, nil
}

func (r *Repository) indicatorFetchers(ctx context.Context) ([]indicatorFetcher, error) {
	fetchers := []indicatorFetcher{
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			label:     "dumping contracts",
			fetch:     r.getDumpingContractAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
			label:     "minimal dumping contracts",
			fetch:     r.getMinimalDumpingContractAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			label:     "contract diffs",
			fetch:     r.getContractDiffAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
			label:     "contract fragmentation",
			fetch:     r.getContractFragmentationAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
			label:     "customer supplier pairs",
			fetch:     r.getCustomerSupplierPairAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			label:     "problematic contracts",
			fetch:     r.getProblematicContractAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
			label:     "frequent cobidders",
			fetch:     r.getFrequentCobiddersAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			label:     "anomalous prices",
			fetch:     r.getAnomalousPricesAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
			label:     "seasonal year-end spike",
			fetch:     r.getSeasonalYearEndSpikeAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
			label:     "duplicate plan costs",
			fetch:     r.getDuplicatePlanCostsAppearances,
		},
		{
			indicator: pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
			label:     "unit quantity anomalies",
			fetch:     r.getUnitQuantityAnomaliesAppearances,
		},
		{indicator: pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION, label: "direct award concentration", fetch: r.getDirectAwardConcentrationAppearances},
		{indicator: pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED, label: "repeated need", fetch: r.getRepeatedNeedAppearances},
		{indicator: pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION, label: "multi supplier fragmentation", fetch: r.getMultiSupplierFragmentationAppearances},
		{indicator: pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT, label: "payment without act", fetch: r.getPaymentWithoutActAppearances},
		{indicator: pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS, label: "shared supplier contacts", fetch: r.getSharedSupplierContactsAppearances},
		{indicator: pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT, label: "anomalous prepayment", fetch: r.getAnomalousPrepaymentAppearances},
	}
	roles, ok := context_info.GetRoles(ctx)
	if ok && roles.IsAdmin() {
		accessible, err := r.AccessibleAdminGatedIndicators(ctx)
		if err != nil {
			return nil, err
		}
		filtered := fetchers[:0]
		for _, fetcher := range fetchers {
			if !isAdminOnlyCompanyIndicator(fetcher.indicator) || accessible[fetcher.indicator] {
				filtered = append(filtered, fetcher)
			}
		}
		return filtered, nil
	}
	public := fetchers[:0]
	for _, fetcher := range fetchers {
		if !isAdminOnlyCompanyIndicator(fetcher.indicator) {
			public = append(public, fetcher)
		}
	}
	return public, nil
}

func isAdminOnlyCompanyIndicator(indicator pbshared.SortIndicator) bool {
	for _, gated := range reportAdminGatedIndicators() {
		if indicator == gated {
			return true
		}
	}
	return false
}

func (r *Repository) AccessibleAdminGatedIndicators(
	ctx context.Context,
) (map[pbshared.SortIndicator]bool, error) {
	accessibleKeys, err := r.accessibleAdminGatedIndicators(ctx)
	if err != nil {
		return nil, err
	}

	accessible := make(map[pbshared.SortIndicator]bool, len(accessibleKeys))
	for _, indicator := range reportAdminGatedIndicators() {
		if accessibleKeys[adminGatedIndicatorKey(indicator)] {
			accessible[indicator] = true
		}
	}
	return accessible, nil
}

func (r *Repository) accessibleAdminGatedIndicators(ctx context.Context) (map[string]bool, error) {
	roles, ok := context_info.GetRoles(ctx)
	if !ok || !roles.IsAdmin() {
		return map[string]bool{}, nil
	}
	roleIDs := make([]int32, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, int32(role))
	}
	rows, err := r.queries.ListAccessibleAdminGatedIndicators(
		ctx,
		db.ListAccessibleAdminGatedIndicatorsParams{
			Indicators: adminGatedIndicatorKeys(),
			RoleIds:    roleIDs,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("query indicator access flags: %w", err)
	}

	accessible := make(map[string]bool, len(rows))
	for _, indicator := range rows {
		accessible[indicator] = true
	}
	return accessible, nil
}

func reportAdminGatedIndicators() []pbshared.SortIndicator {
	return []pbshared.SortIndicator{
		pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE,
		pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS,
		pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES,
		pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION,
		pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED,
		pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION,
		pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT,
		pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS,
		pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT,
	}
}

func adminGatedIndicatorKeys() []string {
	indicators := reportAdminGatedIndicators()
	keys := make([]string, 0, len(indicators))
	for _, indicator := range indicators {
		keys = append(keys, adminGatedIndicatorKey(indicator))
	}
	return keys
}

func adminGatedIndicatorKey(indicator pbshared.SortIndicator) string {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		return "seasonal_year_end_spike"
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		return "duplicate_plan_costs"
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return "unit_quantity_anomalies"
	case pbshared.SortIndicator_SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION:
		return directAwardConcentrationKey
	case pbshared.SortIndicator_SORT_INDICATOR_REPEATED_NEED:
		return repeatedNeedKey
	case pbshared.SortIndicator_SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION:
		return multiSupplierFragmentationKey
	case pbshared.SortIndicator_SORT_INDICATOR_PAYMENT_WITHOUT_ACT:
		return paymentWithoutActKey
	case pbshared.SortIndicator_SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS:
		return sharedSupplierContactsKey
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PREPAYMENT:
		return anomalousPrepaymentKey
	default:
		return ""
	}
}

func (r *Repository) getCompanyIndicatorsByType(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType pbshared.SortIndicator,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getCompanyIndicatorsByType"

	fetchers, err := r.indicatorFetchers(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: indicator access: %w", op, err)
	}
	for _, fetcher := range fetchers {
		if fetcher.indicator != indicatorType {
			continue
		}
		appearances, fetchErr := fetcher.fetch(ctx, bin, year, limit, offset)
		if fetchErr != nil {
			return nil, fmt.Errorf("%s: %s: %w", op, fetcher.label, fetchErr)
		}
		return appearances, nil
	}

	return []company_indicators.IndicatorAppearance{}, nil
}

func (r *Repository) getCompanyIndicatorsAll(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getCompanyIndicatorsAll"
	fetchers, err := r.indicatorFetchers(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: indicator access: %w", op, err)
	}
	if limit == 0 {
		var appearances []company_indicators.IndicatorAppearance
		for _, fetcher := range fetchers {
			apps, fetchErr := fetcher.fetch(ctx, bin, year, 0, 0)
			if fetchErr != nil {
				return nil, fmt.Errorf("%s: %s: %w", op, fetcher.label, fetchErr)
			}
			appearances = append(appearances, apps...)
		}
		return appearances, nil
	}

	summary, err := r.GetCompanyIndicatorsSummary(ctx, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: summary: %w", op, err)
	}

	var appearances []company_indicators.IndicatorAppearance
	remainingOffset := offset
	remainingLimit := limit
	for _, fetcher := range fetchers {
		count := uint64(indicatorCountFromSummary(summary, fetcher.indicator))
		if remainingOffset >= count {
			remainingOffset -= count
			continue
		}

		fetchLimit := remainingLimit
		available := count - remainingOffset
		if available < fetchLimit {
			fetchLimit = available
		}

		apps, fetchErr := fetcher.fetch(ctx, bin, year, fetchLimit, remainingOffset)
		if fetchErr != nil {
			return nil, fmt.Errorf("%s: %s: %w", op, fetcher.label, fetchErr)
		}
		appearances = append(appearances, apps...)
		remainingLimit -= uint64(len(apps))
		remainingOffset = 0
		if remainingLimit == 0 {
			break
		}
	}

	return appearances, nil
}

func indicatorCountFromSummary(
	summary *company_indicators.IndicatorSummary,
	indicator pbshared.SortIndicator,
) int32 {
	switch indicator {
	case pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING:
		return summary.DumpingContractsCount
	case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING:
		return summary.MinimalDumpingContractsCount
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE:
		return summary.ContractDiffCount
	case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
		return summary.ContractFragmentationCount
	case pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY:
		return summary.CustomerSupplierPairCount
	case pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS:
		return summary.ProblematicContractsCount
	case pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS:
		return summary.FrequentCobiddersCount
	case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
		return summary.AnomalousPricesCount
	case pbshared.SortIndicator_SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE:
		return summary.SeasonalYearEndSpikeCount
	case pbshared.SortIndicator_SORT_INDICATOR_DUPLICATE_PLAN_COSTS:
		return summary.DuplicatePlanCostsCount
	case pbshared.SortIndicator_SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES:
		return summary.UnitQuantityAnomaliesCount
	case pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
		pbshared.SortIndicator_SORT_INDICATOR_ALL:
		return summary.TotalCount
	}
	return 0
}

func (r *Repository) getDumpingContractAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getDumpingContractAppearances"

	rows, err := r.queries.GetCompanyIndicatorSuperDumpingAppearances(
		ctx,
		db.GetCompanyIndicatorSuperDumpingAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterpartyBin := companyRoleAndCounterparty(bin, row.CustomerBin, row.SupplierBin)
		createdAt := stringValue(row.CreatedAt)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       createdAt,
			Details: company_indicators.DumpingContractAppearance{
				ID:                row.ID,
				DumpingPercentage: row.DumpingPercentage,
				TotalPlannedSum:   row.TotalPlannedSum,
				TotalContractSum:  row.TotalContractSum,
				FaktTradeMethod:   row.FaktTradeName,
				CounterpartyBIN:   counterpartyBin,
				Year:              row.Year,
				CreatedAt:         createdAt,
			},
		})
	}

	return appearances, nil
}

func (r *Repository) getMinimalDumpingContractAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getMinimalDumpingContractAppearances"

	rows, err := r.queries.GetCompanyIndicatorMinimalDumpingAppearances(
		ctx,
		db.GetCompanyIndicatorMinimalDumpingAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterpartyBin := companyRoleAndCounterparty(bin, row.CustomerBin, row.SupplierBin)
		createdAt := stringValue(row.CreatedAt)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       createdAt,
			Details: company_indicators.DumpingContractAppearance{
				ID:                row.ID,
				DumpingPercentage: row.DumpingPercentage,
				TotalPlannedSum:   row.TotalPlannedSum,
				TotalContractSum:  row.TotalContractSum,
				FaktTradeMethod:   row.FaktTradeName,
				CounterpartyBIN:   counterpartyBin,
				Year:              row.Year,
				CreatedAt:         createdAt,
			},
		})
	}

	return appearances, nil
}

func (r *Repository) getContractDiffAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getContractDiffAppearances"

	rows, err := r.queries.GetCompanyIndicatorContractDiffAppearances(
		ctx,
		db.GetCompanyIndicatorContractDiffAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterpartyBin := companyRoleAndCounterparty(bin, row.CustomerBin, row.SupplierBin)
		createdAt := stringValue(row.CreatedAt)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       createdAt,
			Details: company_indicators.ContractDiffAppearance{
				ID:                     row.ID,
				ContractSumDiffPercent: row.ContractSumDiffPercent,
				ContractCount:          row.ContractCount,
				FaktTradeMethod:        row.FaktTradeName,
				CounterpartyBIN:        counterpartyBin,
				Year:                   row.Year,
				CreatedAt:              createdAt,
			},
		})
	}

	return appearances, nil
}

func (r *Repository) getContractFragmentationAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getContractFragmentationAppearances"

	rows, err := r.queries.GetCompanyIndicatorContractFragmentationAppearances(
		ctx,
		db.GetCompanyIndicatorContractFragmentationAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterpartyBin := companyRoleAndCounterparty(bin, row.CustomerBin, row.SupplierBin)
		calculatedAt := stringValue(row.CalculatedAt)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       calculatedAt,
			Details: company_indicators.ContractFragmentationAppearance{
				ID:              row.ID,
				RefEnstruCode:   row.RefEnstruCode,
				FaktTradeMethod: row.FaktTradeName,
				MonthStart:      row.MonthStart,
				MonthEnd:        row.MonthEnd,
				TotalSum:        row.TotalSum,
				AvgMonthSum:     row.AvgMonthSum,
				MonthsCount:     row.MonthsCount,
				ContractCount:   row.ContractCount,
				CounterpartyBIN: counterpartyBin,
				Year:            row.Year,
				CreatedAt:       calculatedAt,
			},
		})
	}

	return appearances, nil
}

func (r *Repository) getCustomerSupplierPairAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getCustomerSupplierPairAppearances"

	rows, err := r.queries.GetCompanyIndicatorPartnershipIntensityAppearances(
		ctx,
		db.GetCompanyIndicatorPartnershipIntensityAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterpartyBin := companyRoleAndCounterparty(bin, row.CustomerBin, row.SupplierBin)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       row.CreatedAt,
			Details: company_indicators.CustomerSupplierPairAppearance{
				ID:                 row.ID,
				Count:              row.Count,
				CustomerPercentage: row.CustomerPercentage * percentageMultiplier,
				SupplierPercentage: row.SupplierPercentage * percentageMultiplier,
				CounterpartyBIN:    counterpartyBin,
				Year:               row.Year,
				CreatedAt:          row.CreatedAt,
			},
		})
	}

	return appearances, nil
}

func (r *Repository) getProblematicContractAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getProblematicContractAppearances"

	rows, err := r.queries.GetCompanyIndicatorAcceleratedPaymentsAppearances(
		ctx,
		db.GetCompanyIndicatorAcceleratedPaymentsAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterpartyBin := companyRoleAndCounterparty(bin, row.CustomerBin, row.SupplierBin)
		crdate := stringValue(row.Crdate)
		payDate := stringValue(row.PayDate)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       row.CreatedAt,
			Details: company_indicators.ProblematicContractAppearance{
				ID:                row.ID,
				ContractNumberSys: row.ContractNumberSys,
				Crdate:            crdate,
				PayDate:           payDate,
				ActTypes:          row.ActTypes,
				PaySum:            row.PaySum,
				FaktTradeMethod:   row.FaktTradeName,
				CounterpartyBIN:   counterpartyBin,
				Year:              row.Year,
				CreatedAt:         row.CreatedAt,
			},
		})
	}

	return appearances, nil
}

func (r *Repository) getFrequentCobiddersAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getFrequentCobiddersAppearances"

	if limit == 0 {
		pairs, err := r.getFrequentCobidderPairAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: pairs: %w", op, err)
		}

		triples, err := r.getFrequentCobidderTripleAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: triples: %w", op, err)
		}
		return append(pairs, triples...), nil
	}

	summary, err := r.GetCompanyIndicatorsSummary(ctx, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: summary: %w", op, err)
	}

	counts := []struct {
		label string
		count uint64
		fetch indicatorFetchFunc
	}{
		{
			label: "pairs",
			count: uint64(summary.FrequentCobiddersPairsCount),
			fetch: r.getFrequentCobidderPairAppearances,
		},
		{
			label: "triples",
			count: uint64(summary.FrequentCobiddersTriplesCount),
			fetch: r.getFrequentCobidderTripleAppearances,
		},
	}

	var allAppearances []company_indicators.IndicatorAppearance
	remainingOffset := offset
	remainingLimit := limit
	for _, item := range counts {
		if remainingOffset >= item.count {
			remainingOffset -= item.count
			continue
		}

		fetchLimit := remainingLimit
		available := item.count - remainingOffset
		if available < fetchLimit {
			fetchLimit = available
		}

		apps, fetchErr := item.fetch(ctx, bin, year, fetchLimit, remainingOffset)
		if fetchErr != nil {
			return nil, fmt.Errorf("%s: %s: %w", op, item.label, fetchErr)
		}
		allAppearances = append(allAppearances, apps...)
		remainingLimit -= uint64(len(apps))
		remainingOffset = 0
		if remainingLimit == 0 {
			break
		}
	}

	return allAppearances, nil
}

func (r *Repository) getFrequentCobidderPairAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	rows, err := r.queries.GetCompanyIndicatorJointBidderPairsAppearances(
		ctx,
		db.GetCompanyIndicatorJointBidderPairsAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, err
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		counterpartyBin := row.ParticipantBin2
		participantTotal := row.Participant1Total
		participantPercentage := row.Participant1Percentage
		counterpartyPercentage := row.Participant2Percentage
		if bin == row.ParticipantBin2 {
			counterpartyBin = row.ParticipantBin1
			participantTotal = row.Participant2Total
			participantPercentage = row.Participant2Percentage
			counterpartyPercentage = row.Participant1Percentage
		}

		createdAt := stringValue(row.CreatedAt)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
			Role:            pb.CompanyRole_COMPANY_ROLE_TENDER_PARTICIPANT,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       createdAt,
			Details: company_indicators.FrequentCobiddersAppearance{
				ID:                     row.ID,
				JointTenderCount:       row.JointTenderCount,
				ParticipantTotal:       participantTotal,
				ParticipantPercentage:  participantPercentage,
				CounterpartyPercentage: counterpartyPercentage,
				MaxPercentage:          row.MaxPercentage,
				CounterpartyBIN:        counterpartyBin,
				Year:                   row.Year,
				CreatedAt:              createdAt,
			},
		})
	}

	return appearances, nil
}

func (r *Repository) getFrequentCobidderTripleAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	rows, err := r.queries.GetCompanyIndicatorJointBidderTriplesAppearances(
		ctx,
		db.GetCompanyIndicatorJointBidderTriplesAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, err
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		counterpartyBin := row.ParticipantBin2
		participantTotal := row.Participant1Total
		participantPercentage := row.Participant1Percentage
		counterpartyPercentage := row.Participant2Percentage

		switch bin {
		case row.ParticipantBin2:
			counterpartyBin = row.ParticipantBin1
			participantTotal = row.Participant2Total
			participantPercentage = row.Participant2Percentage
			counterpartyPercentage = row.Participant1Percentage
		case row.ParticipantBin3:
			counterpartyBin = row.ParticipantBin1 + "," + row.ParticipantBin2
			participantTotal = row.Participant3Total
			participantPercentage = row.Participant3Percentage
			counterpartyPercentage = row.MaxPercentage
		}

		createdAt := stringValue(row.CreatedAt)
		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
			Role:            pb.CompanyRole_COMPANY_ROLE_TENDER_PARTICIPANT,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       createdAt,
			Details: company_indicators.FrequentCobiddersAppearance{
				ID:                     row.ID,
				JointTenderCount:       row.JointTenderCount,
				ParticipantTotal:       participantTotal,
				ParticipantPercentage:  participantPercentage,
				CounterpartyPercentage: counterpartyPercentage,
				MaxPercentage:          row.MaxPercentage,
				CounterpartyBIN:        counterpartyBin,
				Year:                   row.Year,
				CreatedAt:              createdAt,
			},
		})
	}

	return appearances, nil
}

func (r *Repository) getAnomalousPricesAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getAnomalousPricesAppearances"

	rows, err := r.queries.GetCompanyIndicatorAnomalousPricesAppearances(
		ctx,
		db.GetCompanyIndicatorAnomalousPricesAppearancesParams{
			Bin:         bin,
			Year:        year,
			OffsetCount: int64(offset),
			LimitCount:  int64(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	appearances := make([]company_indicators.IndicatorAppearance, 0, len(rows))
	for _, row := range rows {
		role, counterpartyBin := companyRoleAndCounterparty(bin, row.CustomerBin, row.SupplierBin)
		enstruDeviationPct, numericErr := sqlcutil.NumericPtr(row.EnstruDeviationPct)
		if numericErr != nil {
			return nil, fmt.Errorf("%s: enstru deviation: %w", op, numericErr)
		}
		goszakupDeviationPct, numericErr := sqlcutil.NumericPtr(row.GoszakupDeviationPct)
		if numericErr != nil {
			return nil, fmt.Errorf("%s: goszakup deviation: %w", op, numericErr)
		}

		appearances = append(appearances, company_indicators.IndicatorAppearance{
			ID:              row.ID,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            row.Year,
			CreatedAt:       row.CreatedAt,
			Details: company_indicators.AnomalousPricesAppearance{
				ID:                   row.ID,
				ContractID:           row.ContractID,
				RefEnstruCode:        row.RefEnstruCode,
				ActualPrice:          row.ActualPrice,
				EnstruDeviationPct:   enstruDeviationPct,
				GoszakupDeviationPct: goszakupDeviationPct,
				CounterpartyBIN:      counterpartyBin,
				Year:                 row.Year,
				CreatedAt:            row.CreatedAt,
			},
		})
	}

	return appearances, nil
}

func companyRoleAndCounterparty(
	bin string,
	customerBin string,
	supplierBin string,
) (pb.CompanyRole, string) {
	if bin == supplierBin {
		return pb.CompanyRole_COMPANY_ROLE_SUPPLIER, customerBin
	}
	return pb.CompanyRole_COMPANY_ROLE_CUSTOMER, supplierBin
}

func stringValue(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case []byte:
		return string(typed)
	case nil:
		return ""
	default:
		return fmt.Sprint(typed)
	}
}
