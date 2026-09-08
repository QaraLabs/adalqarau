package companyindicators

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"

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
	indicator company_indicators.IndicatorType
	label     string
	fetch     indicatorFetchFunc
}

// GetCompanyIndicators retrieves all appearances of a company across all indicators.
func (r *Repository) GetCompanyIndicators(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType *company_indicators.IndicatorType,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.GetCompanyIndicators"

	if indicatorType != nil &&
		*indicatorType != company_indicators.IndicatorUnspecified &&
		*indicatorType != company_indicators.IndicatorAll {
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
			indicator: company_indicators.IndicatorSuperDumping,
			label:     "dumping contracts",
			fetch:     r.getDumpingContractAppearances,
		},
		{
			indicator: company_indicators.IndicatorMinimalDumping,
			label:     "minimal dumping contracts",
			fetch:     r.getMinimalDumpingContractAppearances,
		},
		{
			indicator: company_indicators.IndicatorContractSumIncrease,
			label:     "contract diffs",
			fetch:     r.getContractDiffAppearances,
		},
		{
			indicator: company_indicators.IndicatorContractFragmentation,
			label:     "contract fragmentation",
			fetch:     r.getContractFragmentationAppearances,
		},
		{
			indicator: company_indicators.IndicatorPartnershipIntensity,
			label:     "customer supplier pairs",
			fetch:     r.getCustomerSupplierPairAppearances,
		},
		{
			indicator: company_indicators.IndicatorAcceleratedPayments,
			label:     "problematic contracts",
			fetch:     r.getProblematicContractAppearances,
		},
		{
			indicator: company_indicators.IndicatorJointBidders,
			label:     "frequent cobidders",
			fetch:     r.getFrequentCobiddersAppearances,
		},
		{
			indicator: company_indicators.IndicatorAnomalousPrices,
			label:     "anomalous prices",
			fetch:     r.getAnomalousPricesAppearances,
		},
		{
			indicator: company_indicators.IndicatorSeasonalYearEndSpike,
			label:     "seasonal year-end spike",
			fetch:     r.getSeasonalYearEndSpikeAppearances,
		},
		{
			indicator: company_indicators.IndicatorDuplicatePlanCosts,
			label:     "duplicate plan costs",
			fetch:     r.getDuplicatePlanCostsAppearances,
		},
		{
			indicator: company_indicators.IndicatorUnitQuantityAnomalies,
			label:     "unit quantity anomalies",
			fetch:     r.getUnitQuantityAnomaliesAppearances,
		},
		{indicator: company_indicators.IndicatorDirectAwardConcentration, label: "direct award concentration", fetch: r.getDirectAwardConcentrationAppearances},
		{indicator: company_indicators.IndicatorRepeatedNeed, label: "repeated need", fetch: r.getRepeatedNeedAppearances},
		{indicator: company_indicators.IndicatorMultiSupplierFragmentation, label: "multi supplier fragmentation", fetch: r.getMultiSupplierFragmentationAppearances},
		{indicator: company_indicators.IndicatorPaymentWithoutAct, label: "payment without act", fetch: r.getPaymentWithoutActAppearances},
		{indicator: company_indicators.IndicatorSharedSupplierContacts, label: "shared supplier contacts", fetch: r.getSharedSupplierContactsAppearances},
		{indicator: company_indicators.IndicatorAnomalousPrepayment, label: "anomalous prepayment", fetch: r.getAnomalousPrepaymentAppearances},
	}
	return fetchers, nil
}

func (r *Repository) AccessibleAdminGatedIndicators(
	ctx context.Context,
) (map[company_indicators.IndicatorType]bool, error) {
	accessibleKeys, err := r.accessibleAdminGatedIndicators(ctx)
	if err != nil {
		return nil, err
	}

	accessible := make(map[company_indicators.IndicatorType]bool, len(accessibleKeys))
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

func reportAdminGatedIndicators() []company_indicators.IndicatorType {
	return []company_indicators.IndicatorType{
		company_indicators.IndicatorSeasonalYearEndSpike,
		company_indicators.IndicatorDuplicatePlanCosts,
		company_indicators.IndicatorUnitQuantityAnomalies,
		company_indicators.IndicatorDirectAwardConcentration,
		company_indicators.IndicatorRepeatedNeed,
		company_indicators.IndicatorMultiSupplierFragmentation,
		company_indicators.IndicatorPaymentWithoutAct,
		company_indicators.IndicatorSharedSupplierContacts,
		company_indicators.IndicatorAnomalousPrepayment,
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

func adminGatedIndicatorKey(indicator company_indicators.IndicatorType) string {
	switch indicator {
	case company_indicators.IndicatorSeasonalYearEndSpike:
		return "seasonal_year_end_spike"
	case company_indicators.IndicatorDuplicatePlanCosts:
		return "duplicate_plan_costs"
	case company_indicators.IndicatorUnitQuantityAnomalies:
		return "unit_quantity_anomalies"
	case company_indicators.IndicatorDirectAwardConcentration:
		return directAwardConcentrationKey
	case company_indicators.IndicatorRepeatedNeed:
		return repeatedNeedKey
	case company_indicators.IndicatorMultiSupplierFragmentation:
		return multiSupplierFragmentationKey
	case company_indicators.IndicatorPaymentWithoutAct:
		return paymentWithoutActKey
	case company_indicators.IndicatorSharedSupplierContacts:
		return sharedSupplierContactsKey
	case company_indicators.IndicatorAnomalousPrepayment:
		return anomalousPrepaymentKey
	default:
		return ""
	}
}

func (r *Repository) getCompanyIndicatorsByType(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType company_indicators.IndicatorType,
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
	if year == 0 {
		summary, summaryErr := r.GetCompanyIndicatorsSummary(ctx, bin, year)
		if summaryErr != nil {
			return nil, fmt.Errorf("%s: summary: %w", op, summaryErr)
		}
		// The published summary also defines the visible signal set. Avoid
		// probing nationwide source tables for categories absent from this BIN.
		fetchers = slices.DeleteFunc(fetchers, func(fetcher indicatorFetcher) bool {
			return indicatorCountFromSummary(summary, fetcher.indicator, year) == 0
		})
		return fetchCompanyAppearancesPage(ctx, bin, year, limit, offset, fetchers)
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
		count := uint64(indicatorCountFromSummary(summary, fetcher.indicator, year))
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
	indicator company_indicators.IndicatorType,
	year int32,
) int32 {
	switch indicator {
	case company_indicators.IndicatorSuperDumping:
		return summary.DumpingContractsCount
	case company_indicators.IndicatorMinimalDumping:
		return summary.MinimalDumpingContractsCount
	case company_indicators.IndicatorContractSumIncrease:
		return summary.ContractDiffCount
	case company_indicators.IndicatorContractFragmentation:
		return summary.ContractFragmentationCount
	case company_indicators.IndicatorPartnershipIntensity:
		return summary.CustomerSupplierPairCount
	case company_indicators.IndicatorAcceleratedPayments:
		return summary.ProblematicContractsCount
	case company_indicators.IndicatorJointBidders:
		return summary.FrequentCobiddersCount
	case company_indicators.IndicatorAnomalousPrices:
		return summary.AnomalousPricesCount
	case company_indicators.IndicatorSeasonalYearEndSpike:
		return summary.SeasonalYearEndSpikeCount
	case company_indicators.IndicatorDuplicatePlanCosts:
		return summary.DuplicatePlanCostsCount
	case company_indicators.IndicatorUnitQuantityAnomalies:
		return summary.UnitQuantityAnomaliesCount
	case company_indicators.IndicatorDirectAwardConcentration,
		company_indicators.IndicatorRepeatedNeed,
		company_indicators.IndicatorMultiSupplierFragmentation,
		company_indicators.IndicatorPaymentWithoutAct,
		company_indicators.IndicatorSharedSupplierContacts,
		company_indicators.IndicatorAnomalousPrepayment:
		for _, stat := range summary.IndicatorStats {
			if stat.IndicatorType != indicator {
				continue
			}
			if year == 0 {
				return stat.TotalCount
			}
			return stat.SelectedYearCount
		}
		return 0
	case company_indicators.IndicatorUnspecified,
		company_indicators.IndicatorAll:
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorSuperDumping,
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorMinimalDumping,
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorContractSumIncrease,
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorContractFragmentation,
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorPartnershipIntensity,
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorAcceleratedPayments,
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

	if year == 0 {
		return fetchCompanyAppearancesPage(ctx, bin, year, limit, offset, []indicatorFetcher{
			{label: "pairs", fetch: r.getFrequentCobidderPairAppearances},
			{label: "triples", fetch: r.getFrequentCobidderTripleAppearances},
		})
	}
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorJointBidders,
			Role:            company_indicators.CompanyRoleTenderParticipant,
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorJointBidders,
			Role:            company_indicators.CompanyRoleTenderParticipant,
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
			RegionIds: companyRegionIDs(ctx), HasAllRegions: companyHasAllRegions(ctx),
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
			IndicatorType:   company_indicators.IndicatorAnomalousPrices,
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
) (company_indicators.CompanyRole, string) {
	if bin == supplierBin {
		return company_indicators.CompanyRoleSupplier, customerBin
	}
	return company_indicators.CompanyRoleCustomer, supplierBin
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

// Each source is ordered by year descending and ID. Its first offset+limit rows
// suffice to select a global page without loading every historical appearance.
func fetchCompanyAppearancesPage(ctx context.Context, bin string, year int32, limit, offset uint64, fetchers []indicatorFetcher) ([]company_indicators.IndicatorAppearance, error) {
	fetchLimit := uint64(0)
	if limit > 0 {
		fetchLimit = offset + limit
	}
	var appearances []company_indicators.IndicatorAppearance
	for _, fetcher := range fetchers {
		rows, err := fetcher.fetch(ctx, bin, year, fetchLimit, 0)
		if err != nil {
			return nil, fmt.Errorf("fetch company appearances %s: %w", fetcher.label, err)
		}
		appearances = append(appearances, rows...)
	}
	slices.SortStableFunc(appearances, func(a, b company_indicators.IndicatorAppearance) int {
		if order := cmp.Compare(b.Year, a.Year); order != 0 {
			return order
		}
		if order := cmp.Compare(a.ID, b.ID); order != 0 {
			return order
		}
		return cmp.Compare(a.IndicatorType, b.IndicatorType)
	})
	if offset >= uint64(len(appearances)) {
		return nil, nil
	}
	end := uint64(len(appearances))
	if limit > 0 {
		end = min(end, offset+limit)
	}
	return appearances[offset:end], nil
}
