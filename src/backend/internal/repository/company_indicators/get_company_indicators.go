package companyindicators

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	company_indicators "github.com/QaraLabs/adalqarau/src/backend/internal/model/company_indicators"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/company_indicators/v1"
	pbshared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	"github.com/jackc/pgx/v5"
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

func (r *Repository) indicatorFetchers() []indicatorFetcher {
	return []indicatorFetcher{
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

	for _, fetcher := range r.indicatorFetchers() {
		if fetcher.indicator != indicatorType {
			continue
		}
		appearances, err := fetcher.fetch(ctx, bin, year, limit, offset)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", op, fetcher.label, err)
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
	if limit == 0 {
		var appearances []company_indicators.IndicatorAppearance
		for _, fetcher := range r.indicatorFetchers() {
			apps, err := fetcher.fetch(ctx, bin, year, 0, 0)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", op, fetcher.label, err)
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
	for _, fetcher := range r.indicatorFetchers() {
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

	queryBuilder := squirrel.Select(
		"dc.id",
		"COALESCE(dc.dumping_percentage, 0)",
		"COALESCE(dc.total_planned_sum, 0)",
		"COALESCE(dc.total_contract_sum, 0)",
		"dc.fakt_trade_name",
		"dc.customer_bin",
		"dc.supplier_bin",
		"dc.year",
		"COALESCE(c.crdate::text, '')",
	).From("indicators.super_dumping dc").
		LeftJoin("contracts c ON dc.id = c.id").
		Where(squirrel.Eq{"dc.status": inReviewStatus}).
		Where(squirrel.Eq{"dc.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"dc.customer_bin": bin},
			squirrel.Eq{"dc.supplier_bin": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"dc.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var appearances []company_indicators.IndicatorAppearance
	for rows.Next() {
		var (
			id                int64
			dumpingPercentage float64
			totalPlannedSum   float64
			totalContractSum  float64
			faktTradeMethod   string
			customerBin       string
			supplierBin       string
			yearVal           int32
			createdAt         string
		)

		err = rows.Scan(
			&id,
			&dumpingPercentage,
			&totalPlannedSum,
			&totalContractSum,
			&faktTradeMethod,
			&customerBin,
			&supplierBin,
			&yearVal,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		role := pb.CompanyRole_COMPANY_ROLE_CUSTOMER
		counterpartyBin := supplierBin
		if bin == supplierBin {
			role = pb.CompanyRole_COMPANY_ROLE_SUPPLIER
			counterpartyBin = customerBin
		}

		appearance := company_indicators.IndicatorAppearance{
			ID:              id,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_SUPER_DUMPING,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            yearVal,
			CreatedAt:       createdAt,
			Details: company_indicators.DumpingContractAppearance{
				ID:                id,
				DumpingPercentage: dumpingPercentage,
				TotalPlannedSum:   totalPlannedSum,
				TotalContractSum:  totalContractSum,
				FaktTradeMethod:   faktTradeMethod,
				CounterpartyBIN:   counterpartyBin,
				Year:              yearVal,
				CreatedAt:         createdAt,
			},
		}

		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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

	queryBuilder := squirrel.Select(
		"mdc.id",
		"COALESCE(mdc.dumping_percentage, 0)",
		"COALESCE(mdc.total_planned_sum, 0)",
		"COALESCE(mdc.total_contract_sum, 0)",
		"mdc.fakt_trade_name",
		"mdc.customer_bin",
		"mdc.supplier_bin",
		"mdc.year",
		"COALESCE(c.crdate::text, '')",
	).From("indicators.minimal_dumping mdc").
		LeftJoin("contracts c ON mdc.id = c.id").
		Where(squirrel.Eq{"mdc.status": inReviewStatus}).
		Where(squirrel.Eq{"mdc.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"mdc.customer_bin": bin},
			squirrel.Eq{"mdc.supplier_bin": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"mdc.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var appearances []company_indicators.IndicatorAppearance
	for rows.Next() {
		var (
			id                int64
			dumpingPercentage float64
			totalPlannedSum   float64
			totalContractSum  float64
			faktTradeMethod   string
			customerBin       string
			supplierBin       string
			yearVal           int32
			createdAt         string
		)

		err = rows.Scan(
			&id,
			&dumpingPercentage,
			&totalPlannedSum,
			&totalContractSum,
			&faktTradeMethod,
			&customerBin,
			&supplierBin,
			&yearVal,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		role := pb.CompanyRole_COMPANY_ROLE_CUSTOMER
		counterpartyBin := supplierBin
		if bin == supplierBin {
			role = pb.CompanyRole_COMPANY_ROLE_SUPPLIER
			counterpartyBin = customerBin
		}

		appearance := company_indicators.IndicatorAppearance{
			ID:              id,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            yearVal,
			CreatedAt:       createdAt,
			Details: company_indicators.DumpingContractAppearance{
				ID:                id,
				DumpingPercentage: dumpingPercentage,
				TotalPlannedSum:   totalPlannedSum,
				TotalContractSum:  totalContractSum,
				FaktTradeMethod:   faktTradeMethod,
				CounterpartyBIN:   counterpartyBin,
				Year:              yearVal,
				CreatedAt:         createdAt,
			},
		}

		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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

	queryBuilder := squirrel.Select(
		"cd.id",
		"COALESCE(cd.contract_sum_diff_percent, 0)",
		"cd.contract_count",
		"cd.fakt_trade_name",
		"cd.customer_bin",
		"cd.supplier_bin",
		"cd.year",
		"COALESCE(c.crdate::text, '')",
	).From("indicators.contract_sum_increase cd").
		LeftJoin("contracts c ON cd.id = c.id").
		Where(squirrel.Eq{"cd.status": inReviewStatus}).
		Where(squirrel.Eq{"cd.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"cd.customer_bin": bin},
			squirrel.Eq{"cd.supplier_bin": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var appearances []company_indicators.IndicatorAppearance
	for rows.Next() {
		var (
			id                     int64
			contractSumDiffPercent float64
			contractCount          int32
			faktTradeMethod        string
			customerBin            string
			supplierBin            string
			yearVal                int32
			createdAt              string
		)

		err = rows.Scan(
			&id,
			&contractSumDiffPercent,
			&contractCount,
			&faktTradeMethod,
			&customerBin,
			&supplierBin,
			&yearVal,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		role := pb.CompanyRole_COMPANY_ROLE_CUSTOMER
		counterpartyBin := supplierBin
		if bin == supplierBin {
			role = pb.CompanyRole_COMPANY_ROLE_SUPPLIER
			counterpartyBin = customerBin
		}

		appearance := company_indicators.IndicatorAppearance{
			ID:              id,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_SUM_INCREASE,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            yearVal,
			CreatedAt:       createdAt,
			Details: company_indicators.ContractDiffAppearance{
				ID:                     id,
				ContractSumDiffPercent: contractSumDiffPercent,
				ContractCount:          contractCount,
				FaktTradeMethod:        faktTradeMethod,
				CounterpartyBIN:        counterpartyBin,
				Year:                   yearVal,
				CreatedAt:              createdAt,
			},
		}

		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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

	queryBuilder := squirrel.Select(
		"cf.id",
		"cf.ref_enstru_code",
		"cf.fakt_trade_name",
		"cf.month_start",
		"cf.month_end",
		"cf.total_sum",
		"cf.avg_month_sum",
		"cf.months_count",
		"cf.contract_count",
		"cf.customer_bin",
		"cf.supplier_bin",
		"cf.year",
		"COALESCE(cf.calculated_at::text, '')",
	).From("indicators.contract_fragmentation cf").
		Where(squirrel.Eq{"cf.status": inReviewStatus}).
		Where(squirrel.Eq{"cf.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"cf.customer_bin": bin},
			squirrel.Eq{"cf.supplier_bin": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cf.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var appearances []company_indicators.IndicatorAppearance
	for rows.Next() {
		var (
			id            int64
			refEnstruCode string
			faktTradeName string
			monthStart    int32
			monthEnd      int32
			totalSum      float64
			avgMonthSum   float64
			monthsCount   int32
			contractCount int32
			customerBin   string
			supplierBin   string
			yearVal       int32
			calculatedAt  string
		)

		err = rows.Scan(
			&id,
			&refEnstruCode,
			&faktTradeName,
			&monthStart,
			&monthEnd,
			&totalSum,
			&avgMonthSum,
			&monthsCount,
			&contractCount,
			&customerBin,
			&supplierBin,
			&yearVal,
			&calculatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		role := pb.CompanyRole_COMPANY_ROLE_CUSTOMER
		counterpartyBin := supplierBin
		if bin == supplierBin {
			role = pb.CompanyRole_COMPANY_ROLE_SUPPLIER
			counterpartyBin = customerBin
		}

		appearance := company_indicators.IndicatorAppearance{
			ID:              id,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            yearVal,
			CreatedAt:       calculatedAt,
			Details: company_indicators.ContractFragmentationAppearance{
				ID:              id,
				RefEnstruCode:   refEnstruCode,
				FaktTradeMethod: faktTradeName,
				MonthStart:      monthStart,
				MonthEnd:        monthEnd,
				TotalSum:        totalSum,
				AvgMonthSum:     avgMonthSum,
				MonthsCount:     monthsCount,
				ContractCount:   contractCount,
				CounterpartyBIN: counterpartyBin,
				Year:            yearVal,
				CreatedAt:       calculatedAt,
			},
		}

		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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

	// All data is in partnership_intensity_years table
	// year=0 for all-time, year>0 for yearly data
	queryBuilder := squirrel.Select(
		"csp.id",
		"COALESCE(csp.count, 0)",
		"COALESCE(csp.customer_percentage, 0)",
		"COALESCE(csp.supplier_percentage, 0)",
		"csp.customer_bin",
		"csp.supplier_bin",
		"csp.year",
		"''", // partnership_intensity_years table doesn't have created_at column
	).From("partnerships.partnership_intensity_years csp").
		Where(squirrel.Eq{"csp.status": inReviewStatus}).
		Where(squirrel.Eq{"csp.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"csp.customer_bin": bin},
			squirrel.Eq{"csp.supplier_bin": bin},
		})

	// Filter by year: year=0 for all-time, specific year for yearly data
	if year == 0 {
		// Show all-time data (year=0 in _years tables)
		queryBuilder = queryBuilder.Where(squirrel.Eq{"csp.year": 0})
	} else {
		// Show data for specific year
		queryBuilder = queryBuilder.Where(squirrel.Eq{"csp.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var appearances []company_indicators.IndicatorAppearance
	for rows.Next() {
		var (
			id                 int64
			count              int32
			customerPercentage float64
			supplierPercentage float64
			customerBin        string
			supplierBin        string
			yearVal            int32
			createdAt          string
		)

		err = rows.Scan(
			&id,
			&count,
			&customerPercentage,
			&supplierPercentage,
			&customerBin,
			&supplierBin,
			&yearVal,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		role := pb.CompanyRole_COMPANY_ROLE_CUSTOMER
		counterpartyBin := supplierBin
		if bin == supplierBin {
			role = pb.CompanyRole_COMPANY_ROLE_SUPPLIER
			counterpartyBin = customerBin
		}

		appearance := company_indicators.IndicatorAppearance{
			ID:              id,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_PARTNERSHIP_INTENSITY,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            yearVal,
			CreatedAt:       createdAt,
			Details: company_indicators.CustomerSupplierPairAppearance{
				ID:                 id,
				Count:              count,
				CustomerPercentage: customerPercentage * percentageMultiplier,
				SupplierPercentage: supplierPercentage * percentageMultiplier,
				CounterpartyBIN:    counterpartyBin,
				Year:               yearVal,
				CreatedAt:          createdAt,
			},
		}

		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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

	queryBuilder := squirrel.Select(
		"pc.id",
		"pc.contract_number_sys",
		"COALESCE(pc.crdate::text, '')",
		"COALESCE(pc.pay_date::text, '')",
		"COALESCE(pc.pay_sum, 0)",
		"COALESCE(pc.act_types, ARRAY[]::text[])",
		"pc.fakt_trade_name",
		"pc.customer_bin",
		"pc.supplier_bin",
		"pc.year",
		"''", // accelerated_payments table doesn't have created_at column
	).From("indicators.accelerated_payments pc").
		Where(squirrel.Eq{"pc.status": inReviewStatus}).
		Where(squirrel.Eq{"pc.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"pc.customer_bin": bin},
			squirrel.Eq{"pc.supplier_bin": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"pc.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var appearances []company_indicators.IndicatorAppearance
	for rows.Next() {
		var (
			id                int64
			contractNumberSys string
			crdate            string
			payDate           string
			paySum            float64
			actTypes          []string
			faktTradeMethod   string
			customerBin       string
			supplierBin       string
			yearVal           int32
			createdAt         string
		)

		err = rows.Scan(
			&id,
			&contractNumberSys,
			&crdate,
			&payDate,
			&paySum,
			&actTypes,
			&faktTradeMethod,
			&customerBin,
			&supplierBin,
			&yearVal,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		role := pb.CompanyRole_COMPANY_ROLE_CUSTOMER
		counterpartyBin := supplierBin
		if bin == supplierBin {
			role = pb.CompanyRole_COMPANY_ROLE_SUPPLIER
			counterpartyBin = customerBin
		}

		appearance := company_indicators.IndicatorAppearance{
			ID:              id,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_ACCELERATED_PAYMENTS,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            yearVal,
			CreatedAt:       createdAt,
			Details: company_indicators.ProblematicContractAppearance{
				ID:                id,
				ContractNumberSys: contractNumberSys,
				Crdate:            crdate,
				PayDate:           payDate,
				ActTypes:          actTypes,
				PaySum:            paySum,
				FaktTradeMethod:   faktTradeMethod,
				CounterpartyBIN:   counterpartyBin,
				Year:              yearVal,
				CreatedAt:         createdAt,
			},
		}

		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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
		var allAppearances []company_indicators.IndicatorAppearance

		apps1, err := r.getFrequentCobiddersAppearancesForTable(
			ctx,
			"partnerships.joint_bidders_2_years",
			bin,
			year,
			common.ParticipantCountPairs,
			0,
			0,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: pairs: %w", op, err)
		}
		allAppearances = append(allAppearances, apps1...)

		apps2, err := r.getFrequentCobiddersAppearancesForTable(
			ctx,
			"partnerships.joint_bidders_3_years",
			bin,
			year,
			common.ParticipantCountTriples,
			0,
			0,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: triples: %w", op, err)
		}
		return append(allAppearances, apps2...), nil
	}

	summary, err := r.GetCompanyIndicatorsSummary(ctx, bin, year)
	if err != nil {
		return nil, fmt.Errorf("%s: summary: %w", op, err)
	}

	counts := []struct {
		table            string
		participantCount int32
		count            uint64
	}{
		{
			table:            "partnerships.joint_bidders_2_years",
			participantCount: common.ParticipantCountPairs,
			count:            uint64(summary.FrequentCobiddersPairsCount),
		},
		{
			table:            "partnerships.joint_bidders_3_years",
			participantCount: common.ParticipantCountTriples,
			count:            uint64(summary.FrequentCobiddersTriplesCount),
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

		apps, fetchErr := r.getFrequentCobiddersAppearancesForTable(
			ctx,
			item.table,
			bin,
			year,
			item.participantCount,
			fetchLimit,
			remainingOffset,
		)
		if fetchErr != nil {
			return nil, fmt.Errorf("%s: %s: %w", op, item.table, fetchErr)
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

func (r *Repository) getFrequentCobiddersAppearancesForTable(
	ctx context.Context,
	tableName string,
	bin string,
	year int32,
	participantCount int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	query, args, err := r.buildFrequentCobiddersQueryForTable(
		tableName,
		bin,
		year,
		participantCount,
		limit,
		offset,
	)
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var appearances []company_indicators.IndicatorAppearance
	for rows.Next() {
		appearance, scanErr := r.scanFrequentCobidderRowForTable(rows, bin, participantCount)
		if scanErr != nil {
			return nil, scanErr
		}
		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return appearances, nil
}

func (r *Repository) buildFrequentCobiddersQueryForTable(
	tableName string,
	bin string,
	year int32,
	participantCount int32,
	limit, offset uint64,
) (string, []interface{}, error) {
	// Build select columns based on participant count
	selectCols := []string{
		"fc.id",
		"fc.participant_bin_1",
		"fc.participant_bin_2",
	}
	if participantCount >= common.ParticipantCountTriples {
		selectCols = append(selectCols, "fc.participant_bin_3")
	}
	if participantCount >= common.ParticipantCountQuadruples {
		selectCols = append(selectCols, "fc.participant_bin_4")
	}
	selectCols = append(selectCols,
		"fc.joint_tender_count",
		"fc.participant_1_total",
		"fc.participant_2_total",
	)
	if participantCount >= common.ParticipantCountTriples {
		selectCols = append(selectCols, "fc.participant_3_total")
	}
	if participantCount >= common.ParticipantCountQuadruples {
		selectCols = append(selectCols, "fc.participant_4_total")
	}
	selectCols = append(selectCols,
		"fc.participant_1_percentage",
		"fc.participant_2_percentage",
	)
	if participantCount >= common.ParticipantCountTriples {
		selectCols = append(selectCols, "fc.participant_3_percentage")
	}
	if participantCount >= common.ParticipantCountQuadruples {
		selectCols = append(selectCols, "fc.participant_4_percentage")
	}
	// _years tables have a real year column
	selectCols = append(
		selectCols,
		"fc.max_percentage",
		"fc.year",
		"COALESCE(fc.created_at::text, '')",
	)

	// Build bin conditions
	binConditions := squirrel.Or{
		squirrel.Eq{"fc.participant_bin_1": bin},
		squirrel.Eq{"fc.participant_bin_2": bin},
	}
	if participantCount >= common.ParticipantCountTriples {
		binConditions = append(binConditions, squirrel.Eq{"fc.participant_bin_3": bin})
	}
	if participantCount >= common.ParticipantCountQuadruples {
		binConditions = append(binConditions, squirrel.Eq{"fc.participant_bin_4": bin})
	}

	queryBuilder := squirrel.Select(selectCols...).
		From(tableName + " fc").
		Where(squirrel.Eq{"fc.status": inReviewStatus}).
		Where(squirrel.Eq{"fc.hidden": false}).
		Where(binConditions)

	// Filter by year: year=0 for all-time, specific year for yearly data
	if year == 0 {
		// Show all-time data (year=0 in _years tables)
		queryBuilder = queryBuilder.Where(squirrel.Eq{"fc.year": 0})
	} else {
		// Show data for specific year
		queryBuilder = queryBuilder.Where(squirrel.Eq{"fc.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	return queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
}

func (r *Repository) scanFrequentCobidderRowForTable(
	rows pgx.Rows,
	bin string,
	participantCount int32,
) (company_indicators.IndicatorAppearance, error) {
	var (
		rowID                                                         int64
		participant1Total, participant2Total                          int32
		participant3Total, participant4Total                          int32
		jointTenderCount, yearVal                                     int32
		participant1Percentage, participant2Percentage, maxPercentage float64
		participant3Percentage, participant4Percentage                float64
		participantBin1, participantBin2, createdAt                   string
		participantBin3, participantBin4                              string
	)

	// Scan based on participant count
	var scanArgs []any
	switch participantCount {
	case common.ParticipantCountPairs:
		scanArgs = []any{
			&rowID, &participantBin1, &participantBin2,
			&jointTenderCount, &participant1Total, &participant2Total,
			&participant1Percentage, &participant2Percentage,
			&maxPercentage, &yearVal, &createdAt,
		}
	case common.ParticipantCountTriples:
		scanArgs = []any{
			&rowID, &participantBin1, &participantBin2, &participantBin3,
			&jointTenderCount, &participant1Total, &participant2Total, &participant3Total,
			&participant1Percentage, &participant2Percentage, &participant3Percentage,
			&maxPercentage, &yearVal, &createdAt,
		}
	default: // participantCount == ParticipantCountQuadruples
		scanArgs = []any{
			&rowID,
			&participantBin1,
			&participantBin2,
			&participantBin3,
			&participantBin4,
			&jointTenderCount,
			&participant1Total,
			&participant2Total,
			&participant3Total,
			&participant4Total,
			&participant1Percentage,
			&participant2Percentage,
			&participant3Percentage,
			&participant4Percentage,
			&maxPercentage,
			&yearVal,
			&createdAt,
		}
	}

	if err := rows.Scan(scanArgs...); err != nil {
		return company_indicators.IndicatorAppearance{}, err
	}

	// Determine counterparty and percentages based on which bin matches
	counterpartyBin := participantBin2
	participantTotal := participant1Total
	participantPercentage := participant1Percentage
	counterpartyPercentage := participant2Percentage

	switch {
	case bin == participantBin2:
		counterpartyBin = participantBin1
		participantTotal = participant2Total
		participantPercentage = participant2Percentage
		counterpartyPercentage = participant1Percentage
	case participantCount >= common.ParticipantCountTriples && bin == participantBin3:
		counterpartyBin = participantBin1 + "," + participantBin2
		participantTotal = participant3Total
		participantPercentage = participant3Percentage
		counterpartyPercentage = maxPercentage
	case participantCount >= common.ParticipantCountQuadruples && bin == participantBin4:
		counterpartyBin = participantBin1 + "," + participantBin2 + "," + participantBin3
		participantTotal = participant4Total
		participantPercentage = participant4Percentage
		counterpartyPercentage = maxPercentage
	}

	return company_indicators.IndicatorAppearance{
		ID:              rowID,
		IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_JOINT_BIDDERS,
		Role:            pb.CompanyRole_COMPANY_ROLE_TENDER_PARTICIPANT,
		CounterpartyBIN: counterpartyBin,
		Year:            yearVal,
		CreatedAt:       createdAt,
		Details: company_indicators.FrequentCobiddersAppearance{
			ID:                     rowID,
			JointTenderCount:       jointTenderCount,
			ParticipantTotal:       participantTotal,
			ParticipantPercentage:  participantPercentage,
			CounterpartyPercentage: counterpartyPercentage,
			MaxPercentage:          maxPercentage,
			CounterpartyBIN:        counterpartyBin,
			Year:                   yearVal,
			CreatedAt:              createdAt,
		},
	}, nil
}

func (r *Repository) getAnomalousPricesAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "company_indicators.Repository.getAnomalousPricesAppearances"

	queryBuilder := squirrel.Select(
		"ap.id",
		"ap.contract_id",
		"ap.ref_enstru_code",
		"ap.actual_price",
		"ap.enstru_deviation_pct",
		"ap.goszakup_deviation_pct",
		"ap.customer_bin",
		"ap.supplier_bin",
		"ap.year",
		"''", // anomalous_prices table doesn't have created_at column
	).From("indicators.anomalous_prices ap").
		Where(squirrel.Eq{"ap.status": inReviewStatus}).
		Where(squirrel.Eq{"ap.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"ap.customer_bin": bin},
			squirrel.Eq{"ap.supplier_bin": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"ap.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var appearances []company_indicators.IndicatorAppearance
	for rows.Next() {
		var (
			id                   int64
			contractID           int64
			refEnstruCode        string
			actualPrice          float64
			enstruDeviationPct   *float64
			goszakupDeviationPct *float64
			customerBin          string
			supplierBin          string
			yearVal              int32
			createdAt            string
		)

		err = rows.Scan(
			&id,
			&contractID,
			&refEnstruCode,
			&actualPrice,
			&enstruDeviationPct,
			&goszakupDeviationPct,
			&customerBin,
			&supplierBin,
			&yearVal,
			&createdAt,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		role := pb.CompanyRole_COMPANY_ROLE_CUSTOMER
		counterpartyBin := supplierBin
		if bin == supplierBin {
			role = pb.CompanyRole_COMPANY_ROLE_SUPPLIER
			counterpartyBin = customerBin
		}

		appearance := company_indicators.IndicatorAppearance{
			ID:              id,
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES,
			Role:            role,
			CounterpartyBIN: counterpartyBin,
			Year:            yearVal,
			CreatedAt:       createdAt,
			Details: company_indicators.AnomalousPricesAppearance{
				ID:                   id,
				ContractID:           contractID,
				RefEnstruCode:        refEnstruCode,
				ActualPrice:          actualPrice,
				EnstruDeviationPct:   enstruDeviationPct,
				GoszakupDeviationPct: goszakupDeviationPct,
				CounterpartyBIN:      counterpartyBin,
				Year:                 yearVal,
				CreatedAt:            createdAt,
			},
		}

		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return appearances, nil
}
