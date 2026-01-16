package company_indicators

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/company_indicators"
	pb "github.com/DACA-Project/daca-api/internal/pb/company_indicators/v1"
	pbshared "github.com/DACA-Project/daca-api/internal/pb/shared/v1"
	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

// percentageMultiplier is used to convert fractions (0-1) to percentages (0-100).
const percentageMultiplier = 100

// GetCompanyIndicators retrieves all appearances of a company across all indicators.
//
//nolint:gocognit,nestif,funlen // Complexity is acceptable for orchestrating multiple indicator queries
func (r *Repository) GetCompanyIndicators(
	ctx context.Context,
	bin string,
	year int32,
	indicatorType *pbshared.SortIndicator,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.GetCompanyIndicators"

	var appearances []company_indicators.IndicatorAppearance

	// If specific indicator is requested, fetch only from that indicator
	if indicatorType != nil &&
		*indicatorType != pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED &&
		*indicatorType != pbshared.SortIndicator_SORT_INDICATOR_ALL {
		switch *indicatorType {
		case pbshared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT:
			apps, err := r.getDumpingContractAppearances(ctx, bin, year, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			appearances = append(appearances, apps...)
		case pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT:
			apps, err := r.getMinimalDumpingContractAppearances(ctx, bin, year, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			appearances = append(appearances, apps...)
		case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF:
			apps, err := r.getContractDiffAppearances(ctx, bin, year, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			appearances = append(appearances, apps...)
		case pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_FRAGMENTATION:
			apps, err := r.getContractFragmentationAppearances(ctx, bin, year, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			appearances = append(appearances, apps...)
		case pbshared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR:
			apps, err := r.getCustomerSupplierPairAppearances(ctx, bin, year, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			appearances = append(appearances, apps...)
		case pbshared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT:
			apps, err := r.getProblematicContractAppearances(ctx, bin, year, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			appearances = append(appearances, apps...)
		case pbshared.SortIndicator_SORT_INDICATOR_FREQUENT_COBIDDERS:
			apps, err := r.getFrequentCobiddersAppearances(ctx, bin, year, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			appearances = append(appearances, apps...)
		case pbshared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES:
			apps, err := r.getAnomalousPricesAppearances(ctx, bin, year, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			appearances = append(appearances, apps...)
		case pbshared.SortIndicator_SORT_INDICATOR_UNSPECIFIED,
			pbshared.SortIndicator_SORT_INDICATOR_ALL:
			// Handled in else block below
		}
	} else {
		// Fetch from all indicators
		apps1, err := r.getDumpingContractAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: dumping contracts: %w", op, err)
		}
		appearances = append(appearances, apps1...)

		apps2, err := r.getMinimalDumpingContractAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: minimal dumping contracts: %w", op, err)
		}
		appearances = append(appearances, apps2...)

		apps3, err := r.getContractDiffAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: contract diffs: %w", op, err)
		}
		appearances = append(appearances, apps3...)

		apps4, err := r.getContractFragmentationAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: contract fragmentation: %w", op, err)
		}
		appearances = append(appearances, apps4...)

		apps5, err := r.getCustomerSupplierPairAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: customer supplier pairs: %w", op, err)
		}
		appearances = append(appearances, apps5...)

		apps6, err := r.getProblematicContractAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: problematic contracts: %w", op, err)
		}
		appearances = append(appearances, apps6...)

		apps7, err := r.getFrequentCobiddersAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: frequent cobidders: %w", op, err)
		}
		appearances = append(appearances, apps7...)

		apps8, err := r.getAnomalousPricesAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: anomalous prices: %w", op, err)
		}
		appearances = append(appearances, apps8...)

		// Apply pagination to combined results
		if limit > 0 {
			start := offset
			end := offset + limit
			if start > uint64(len(appearances)) {
				return []company_indicators.IndicatorAppearance{}, nil
			}
			if end > uint64(len(appearances)) {
				end = uint64(len(appearances))
			}
			appearances = appearances[start:end]
		}
	}

	return appearances, nil
}

//nolint:dupl,funlen // Similar structure but different table schemas and columns
func (r *Repository) getDumpingContractAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.getDumpingContractAppearances"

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
		Where(squirrel.Eq{"dc.status": common.InReview}).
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
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_DUMPING_CONTRACT,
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

//nolint:dupl,funlen // Similar structure but different table schemas and columns
func (r *Repository) getMinimalDumpingContractAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.getMinimalDumpingContractAppearances"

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
		Where(squirrel.Eq{"mdc.status": common.InReview}).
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
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_MINIMAL_DUMPING_CONTRACT,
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

//nolint:funlen // Similar structure but different table schemas and columns
func (r *Repository) getContractDiffAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.getContractDiffAppearances"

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
		Where(squirrel.Eq{"cd.status": common.InReview}).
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
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_CONTRACT_DIFF,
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

//nolint:funlen // Similar structure but different table schemas and columns
func (r *Repository) getContractFragmentationAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.getContractFragmentationAppearances"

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
		Where(squirrel.Eq{"cf.status": common.InReview}).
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

//nolint:funlen // Repository query function with necessary field handling
func (r *Repository) getCustomerSupplierPairAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.getCustomerSupplierPairAppearances"

	// partnership_intensity is an all-time aggregated table (no year column)
	// We select 0 as year placeholder since the model expects a year field
	queryBuilder := squirrel.Select(
		"csp.id",
		"COALESCE(csp.count, 0)",
		"COALESCE(csp.customer_percentage, 0)",
		"COALESCE(csp.supplier_percentage, 0)",
		"csp.customer_bin",
		"csp.supplier_bin",
		"0",  // all-time table has no year column
		"''", // partnership_intensity table doesn't have created_at column
	).From("partnerships.partnership_intensity csp").
		Where(squirrel.Eq{"csp.status": common.InReview}).
		Where(squirrel.Eq{"csp.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"csp.customer_bin": bin},
			squirrel.Eq{"csp.supplier_bin": bin},
		})

	// Note: year filtering is ignored for partnership_intensity since it's all-time data
	_ = year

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
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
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

//nolint:funlen // Repository query function with necessary field handling
func (r *Repository) getProblematicContractAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.getProblematicContractAppearances"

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
		Where(squirrel.Eq{"pc.status": common.InReview}).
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
			IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_PROBLEMATIC_CONTRACT,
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
	const op = "Repository.getFrequentCobiddersAppearances"

	var allAppearances []company_indicators.IndicatorAppearance

	// Query pairs table
	apps1, err := r.getFrequentCobiddersAppearancesForTable(
		ctx,
		"partnerships.joint_bidders_2",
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

	// Query triples table
	apps2, err := r.getFrequentCobiddersAppearancesForTable(
		ctx,
		"partnerships.joint_bidders_3",
		bin,
		year,
		common.ParticipantCountTriples,
		0,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: triples: %w", op, err)
	}
	allAppearances = append(allAppearances, apps2...)

	// Query quadruples table
	apps3, err := r.getFrequentCobiddersAppearancesForTable(
		ctx,
		"partnerships.joint_bidders_4",
		bin,
		year,
		common.ParticipantCountQuadruples,
		0,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: quadruples: %w", op, err)
	}
	allAppearances = append(allAppearances, apps3...)

	// Apply pagination to combined results
	if limit > 0 {
		start := offset
		end := offset + limit
		if start > uint64(len(allAppearances)) {
			return []company_indicators.IndicatorAppearance{}, nil
		}
		if end > uint64(len(allAppearances)) {
			end = uint64(len(allAppearances))
		}
		return allAppearances[start:end], nil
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
	// joint_bidders_2/3/4 are all-time tables without year column
	// Select 0 as placeholder since model expects year field
	selectCols = append(
		selectCols,
		"fc.max_percentage",
		"0", // all-time tables have no year column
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
		Where(squirrel.Eq{"fc.status": common.InReview}).
		Where(squirrel.Eq{"fc.hidden": false}).
		Where(binConditions)

	// Note: year filtering is ignored for joint_bidders tables since they're all-time
	_ = year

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
			&rowID, &participantBin1, &participantBin2, &participantBin3, &participantBin4,
			&jointTenderCount, &participant1Total, &participant2Total, &participant3Total, &participant4Total,
			&participant1Percentage, &participant2Percentage, &participant3Percentage, &participant4Percentage,
			&maxPercentage, &yearVal, &createdAt,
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

	//nolint:gocritic // Cannot use switch for compound conditions
	if bin == participantBin2 {
		counterpartyBin = participantBin1
		participantTotal = participant2Total
		participantPercentage = participant2Percentage
		counterpartyPercentage = participant1Percentage
	} else if participantCount >= common.ParticipantCountTriples && bin == participantBin3 {
		counterpartyBin = participantBin1 + "," + participantBin2
		participantTotal = participant3Total
		participantPercentage = participant3Percentage
		counterpartyPercentage = maxPercentage
	} else if participantCount >= common.ParticipantCountQuadruples && bin == participantBin4 {
		counterpartyBin = participantBin1 + "," + participantBin2 + "," + participantBin3
		participantTotal = participant4Total
		participantPercentage = participant4Percentage
		counterpartyPercentage = maxPercentage
	}

	return company_indicators.IndicatorAppearance{
		ID:              rowID,
		IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_FREQUENT_COBIDDERS,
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

//nolint:funlen // Repository query function with necessary field handling
func (r *Repository) getAnomalousPricesAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.getAnomalousPricesAppearances"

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
		Where(squirrel.Eq{"ap.status": common.InReview}).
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
