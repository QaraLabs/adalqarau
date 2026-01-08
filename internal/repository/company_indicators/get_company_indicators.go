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

		apps4, err := r.getCustomerSupplierPairAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: customer supplier pairs: %w", op, err)
		}
		appearances = append(appearances, apps4...)

		apps5, err := r.getProblematicContractAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: problematic contracts: %w", op, err)
		}
		appearances = append(appearances, apps5...)

		apps6, err := r.getFrequentCobiddersAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: frequent cobidders: %w", op, err)
		}
		appearances = append(appearances, apps6...)

		apps7, err := r.getAnomalousPricesAppearances(ctx, bin, year, 0, 0)
		if err != nil {
			return nil, fmt.Errorf("%s: anomalous prices: %w", op, err)
		}
		appearances = append(appearances, apps7...)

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
	).From("dumping_contracts dc").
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
	).From("minimal_dumping_contracts mdc").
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

//nolint:dupl,funlen // Similar structure but different table schemas and columns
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
	).From("contract_diffs cd").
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

//nolint:funlen // Repository query function with necessary field handling
func (r *Repository) getCustomerSupplierPairAppearances(
	ctx context.Context,
	bin string,
	year int32,
	limit, offset uint64,
) ([]company_indicators.IndicatorAppearance, error) {
	const op = "Repository.getCustomerSupplierPairAppearances"

	queryBuilder := squirrel.Select(
		"csp.id",
		"COALESCE(csp.count, 0)",
		"COALESCE(csp.customer_percentage, 0)",
		"COALESCE(csp.supplier_percentage, 0)",
		"csp.customer_bin",
		"csp.supplier_bin",
		"csp.year",
		"''", // customer_supplier_pairs table doesn't have created_at column
	).From("customer_supplier_pairs csp").
		Where(squirrel.Eq{"csp.status": common.InReview}).
		Where(squirrel.Eq{"csp.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"csp.customer_bin": bin},
			squirrel.Eq{"csp.supplier_bin": bin},
		})

	if year != 0 {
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
		"''", // problematic_contracts table doesn't have created_at column
	).From("problematic_contracts pc").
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

	query, args, err := r.buildFrequentCobiddersQuery(bin, year, limit, offset)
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
		appearance, scanErr := r.scanFrequentCobidderRow(rows, bin)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: %w", op, scanErr)
		}
		appearances = append(appearances, appearance)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return appearances, nil
}

func (r *Repository) buildFrequentCobiddersQuery(
	bin string,
	year int32,
	limit, offset uint64,
) (string, []interface{}, error) {
	queryBuilder := squirrel.Select(
		"fc.id",
		"fc.participant_bin_1",
		"fc.participant_bin_2",
		"fc.joint_tender_count",
		"fc.participant_1_total",
		"fc.participant_2_total",
		"fc.participant_1_percentage",
		"fc.participant_2_percentage",
		"fc.max_percentage",
		"fc.year",
		"COALESCE(fc.created_at::text, '')",
	).From("frequent_cobidders fc").
		Where(squirrel.Eq{"fc.status": common.InReview}).
		Where(squirrel.Eq{"fc.hidden": false}).
		Where(squirrel.Or{
			squirrel.Eq{"fc.participant_bin_1": bin},
			squirrel.Eq{"fc.participant_bin_2": bin},
		})

	if year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"fc.year": year})
	}

	if limit > 0 {
		queryBuilder = queryBuilder.Limit(limit).Offset(offset)
	}

	return queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
}

type frequentCobidderRow struct {
	rowID                                                         int64
	participant1Total, participant2Total                          int32
	jointTenderCount, yearVal                                     int32
	participant1Percentage, participant2Percentage, maxPercentage float64
	participantBin1, participantBin2, createdAt                   string
}

func (r *Repository) scanFrequentCobidderRow(
	rows pgx.Rows,
	bin string,
) (company_indicators.IndicatorAppearance, error) {
	var row frequentCobidderRow
	err := rows.Scan(
		&row.rowID,
		&row.participantBin1,
		&row.participantBin2,
		&row.jointTenderCount,
		&row.participant1Total,
		&row.participant2Total,
		&row.participant1Percentage,
		&row.participant2Percentage,
		&row.maxPercentage,
		&row.yearVal,
		&row.createdAt,
	)
	if err != nil {
		return company_indicators.IndicatorAppearance{}, err
	}

	return r.buildFrequentCobidderAppearance(row, bin), nil
}

func (r *Repository) buildFrequentCobidderAppearance(
	row frequentCobidderRow,
	bin string,
) company_indicators.IndicatorAppearance {
	counterpartyBin := row.participantBin2
	participantTotal := row.participant1Total
	participantPercentage := row.participant1Percentage
	counterpartyPercentage := row.participant2Percentage

	if bin == row.participantBin2 {
		counterpartyBin = row.participantBin1
		participantTotal = row.participant2Total
		participantPercentage = row.participant2Percentage
		counterpartyPercentage = row.participant1Percentage
	}

	return company_indicators.IndicatorAppearance{
		ID:              row.rowID,
		IndicatorType:   pbshared.SortIndicator_SORT_INDICATOR_FREQUENT_COBIDDERS,
		Role:            pb.CompanyRole_COMPANY_ROLE_TENDER_PARTICIPANT,
		CounterpartyBIN: counterpartyBin,
		Year:            row.yearVal,
		CreatedAt:       row.createdAt,
		Details: company_indicators.FrequentCobiddersAppearance{
			ID:                     row.rowID,
			JointTenderCount:       row.jointTenderCount,
			ParticipantTotal:       participantTotal,
			ParticipantPercentage:  participantPercentage,
			CounterpartyPercentage: counterpartyPercentage,
			MaxPercentage:          row.maxPercentage,
			CounterpartyBIN:        counterpartyBin,
			Year:                   row.yearVal,
			CreatedAt:              row.createdAt,
		},
	}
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
	).From("anomalous_prices ap").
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
