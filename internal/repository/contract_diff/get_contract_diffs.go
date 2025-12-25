package contract_diff

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/analysis"
	"github.com/DACA-Project/daca-api/internal/model/common"
	"github.com/DACA-Project/daca-api/internal/model/contract"
	"github.com/DACA-Project/daca-api/internal/model/export"
	"github.com/DACA-Project/daca-api/internal/tools/logger"

	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetContractDiffs(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) ([]analysis.ContractDiff, error) {
	const op = "Repository.GetContractDiffs"

	queryBuilder := squirrel.Select(
		"cd.id",
		"cd.last_id",
		"cd.first_id",
		"cd.contract_sum_diff_percent",
		"cd.fakt_sum_diff_percent",
		"cd.fakt_trade_name",
		"cd.customer_bin",
		"cd.supplier_bin",
		"cd.contract_count",
		"c_first.contract_sum AS first_contract_sum",
		"c_last.contract_sum AS last_contract_sum",
		"c_first.fakt_sum AS first_fakt_sum",
		"c_last.fakt_sum AS last_fakt_sum",
		"cd.status",
		"cd.reason",
		"cd.assigned_to",
		"u.name AS assigned_to_name",
		"c_last.crdate::text AS last_contract_date",
	).From("contract_diffs AS cd").
		LeftJoin("contracts AS c_first ON cd.first_id = c_first.id").
		LeftJoin("contracts AS c_last ON cd.last_id = c_last.id").
		LeftJoin("users AS u ON cd.assigned_to = u.username")

	// Apply status filtering:
	// - If Status > 0, filter by specific status
	// - If Status == 0 (UNSPECIFIED), show all statuses (no filter)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.status": filter.Status})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.fakt_trade_name": filter.FaktTradeMethod})
	}

	if !filter.IsFetchAll {
		if !filter.SearchText.IsEmpty() {
			var searchConditions squirrel.And
			if filter.SearchText.Customer != "" {
				searchConditions = append(
					searchConditions,
					squirrel.ILike{"cd.customer_bin": filter.SearchText.Customer + "%"},
				)
			}
			if filter.SearchText.Supplier != "" {
				searchConditions = append(
					searchConditions,
					squirrel.ILike{"cd.supplier_bin": filter.SearchText.Supplier + "%"},
				)
			}
			if filter.SearchText.ID != "" {
				searchConditions = append(
					searchConditions,
					squirrel.ILike{"CAST(cd.id AS TEXT)": filter.SearchText.ID + "%"},
				)
			}
			if len(searchConditions) > 0 {
				queryBuilder = queryBuilder.Where(searchConditions)
			}
		}
		for _, criterion := range filter.SortCriteria {
			queryBuilder = queryBuilder.OrderBy(criterion)
		}

		queryBuilder = queryBuilder.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
	}

	contractDiffs, err := r.fetchContractDiffs(ctx, queryBuilder)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return contractDiffs, nil
}

func (r *Repository) fetchContractDiffs(
	ctx context.Context,
	queryBuilder squirrel.SelectBuilder,
) ([]analysis.ContractDiff, error) {
	const op = "Repository.fetchContractDiffs"

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var contractDiffs []analysis.ContractDiff
	for rows.Next() {
		var contractDiff analysis.ContractDiff
		err = rows.Scan(
			&contractDiff.ID,
			&contractDiff.LastID,
			&contractDiff.FirstID,
			&contractDiff.ContractSumDiffPercent,
			&contractDiff.FaktSumDiffPercent,
			&contractDiff.FaktTradeName,
			&contractDiff.CustomerBIN,
			&contractDiff.SupplierBIN,
			&contractDiff.ContractCount,
			&contractDiff.FirstContractSum,
			&contractDiff.LastContractSum,
			&contractDiff.FirstFaktSum,
			&contractDiff.LastFaktSum,
			&contractDiff.Status,
			&contractDiff.Reason,
			&contractDiff.AssignedTo,
			&contractDiff.AssignedToName,
			&contractDiff.LastContractDate,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contractDiffs = append(contractDiffs, contractDiff)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return contractDiffs, nil
}

func (r *Repository) GetContractDiffByRootID(
	ctx context.Context,
	rootContractID int64,
) (*analysis.ContractDiff, error) {
	const op = "Repository.GetContractDiffByRootID"

	logger.Debugf(
		ctx,
		"%s: START - Querying contract_diffs for first_id=%d with status=in_review",
		op,
		rootContractID,
	)

	queryBuilder := squirrel.Select(
		"cd.id",
		"cd.last_id",
		"cd.first_id",
		"cd.contract_sum_diff_percent",
		"cd.fakt_sum_diff_percent",
		"cd.fakt_trade_name",
		"cd.customer_bin",
		"cd.supplier_bin",
		"cd.contract_count",
	).From("contract_diffs AS cd").
		Where(squirrel.Eq{"cd.first_id": rootContractID, "cd.status": common.InReview}).
		Limit(1)

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		logger.Errorf(
			ctx,
			"%s: ERROR - Failed to build SQL query for rootContractID=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	logger.Debugf(ctx, "%s: Executing query: %s with args: %v", op, query, args)

	row := r.pool.QueryRow(ctx, query, args...)

	var contractDiff analysis.ContractDiff
	err = row.Scan(
		&contractDiff.ID,
		&contractDiff.LastID,
		&contractDiff.FirstID,
		&contractDiff.ContractSumDiffPercent,
		&contractDiff.FaktSumDiffPercent,
		&contractDiff.FaktTradeName,
		&contractDiff.CustomerBIN,
		&contractDiff.SupplierBIN,
		&contractDiff.ContractCount,
	)
	if err != nil {
		logger.Errorf(
			ctx,
			"%s: ERROR - Failed to scan row for rootContractID=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	logger.Debugf(
		ctx,
		"%s: SUCCESS - Found contract diff: ID=%d, FirstID=%d, LastID=%d, CustomerBIN=%s, SupplierBIN=%s, ContractCount=%d",
		op,
		contractDiff.ID,
		contractDiff.FirstID,
		contractDiff.LastID,
		contractDiff.CustomerBIN,
		contractDiff.SupplierBIN,
		contractDiff.ContractCount,
	)

	return &contractDiff, nil
}

//nolint:funlen // Repository query function with detailed logging
func (r *Repository) GetContractsByRootID(
	ctx context.Context,
	rootContractID int64,
) ([]contract.Contract, error) {
	const op = "Repository.GetContractsByRootID"

	logger.Debugf(ctx, "%s: START - Querying contracts for root_id=%d", op, rootContractID)

	queryBuilder := squirrel.Select(
		"c.id",
		"c.contract_sum",
		"c.fakt_sum",
		"c.fakt_trade_name",
		"c.root_id",
		"c.parent_id",
		"c.customer_bin",
		"c.supplier_bin",
		"c.crdate::text",
		"c.last_update_date::text",
		"c.fin_year",
	).From("contracts AS c").
		Where(squirrel.Eq{"c.root_id": rootContractID}).
		OrderBy("c.id")

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		logger.Errorf(
			ctx,
			"%s: ERROR - Failed to build SQL query for rootContractID=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	logger.Debugf(ctx, "%s: Executing query: %s with args: %v", op, query, args)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		logger.Errorf(
			ctx,
			"%s: ERROR - Query execution failed for rootContractID=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var contracts []contract.Contract
	for rows.Next() {
		var c contract.Contract
		err = rows.Scan(
			&c.ID,
			&c.ContractSum,
			&c.FaktSum,
			&c.FaktTradeName,
			&c.RootID,
			&c.ParentID,
			&c.CustomerBIN,
			&c.SupplierBIN,
			&c.CrDate,
			&c.LastUpdateDate,
			&c.FinYear,
		)
		if err != nil {
			logger.Errorf(
				ctx,
				"%s: ERROR - Failed to scan contract row for rootContractID=%d, error: %v",
				op,
				rootContractID,
				err,
			)
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = append(contracts, c)
	}

	if err = rows.Err(); err != nil {
		logger.Errorf(
			ctx,
			"%s: ERROR - Rows iteration error for rootContractID=%d, error: %v",
			op,
			rootContractID,
			err,
		)
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	logger.Debugf(
		ctx,
		"%s: SUCCESS - Found %d contracts for rootContractID=%d",
		op,
		len(contracts),
		rootContractID,
	)

	// Log first few contracts for debugging (limit to avoid log flooding)
	maxLogContracts := 5
	for i, c := range contracts {
		if i >= maxLogContracts {
			logger.Debugf(
				ctx,
				"%s: ... and %d more contracts (not logged)",
				op,
				len(contracts)-maxLogContracts,
			)
			break
		}
		logger.Debugf(
			ctx,
			"%s: Contract[%d]: ID=%d, ParentID=%d, RootID=%d, ContractSum=%v, FaktSum=%v",
			op,
			i,
			c.ID,
			c.ParentID,
			c.RootID,
			c.ContractSum,
			c.FaktSum,
		)
	}

	return contracts, nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "Repository.GetAvailableYears"

	const query = "SELECT DISTINCT year FROM contract_diffs ORDER BY year ASC"

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		err = rows.Scan(&year)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		years = append(years, year)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	const op = "Repository.GetAvailableFaktTradeMethods"

	const query = "SELECT DISTINCT fakt_trade_name FROM contract_diffs WHERE fakt_trade_name != '' ORDER BY fakt_trade_name ASC"

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var faktTradeNames []string
	for rows.Next() {
		var faktTradeName string
		err = rows.Scan(&faktTradeName)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		faktTradeNames = append(faktTradeNames, faktTradeName)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return faktTradeNames, nil
}

func (r *Repository) GetTotalContractDiffsCount(
	ctx context.Context,
	filter export.GetIndicatorFilter,
) (int64, error) {
	queryBuilder := squirrel.Select("COUNT(*)").
		From("contract_diffs AS cd")

	// Apply status filtering (same logic as GetContractDiffs)
	if filter.Status > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.status": filter.Status})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.fakt_trade_name": filter.FaktTradeMethod})
	}

	if !filter.SearchText.IsEmpty() {
		var searchConditions squirrel.And
		if filter.SearchText.Customer != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"cd.customer_bin": filter.SearchText.Customer + "%"},
			)
		}
		if filter.SearchText.Supplier != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"cd.supplier_bin": filter.SearchText.Supplier + "%"},
			)
		}
		if filter.SearchText.ID != "" {
			searchConditions = append(
				searchConditions,
				squirrel.ILike{"CAST(cd.id AS TEXT)": filter.SearchText.ID + "%"},
			)
		}
		if len(searchConditions) > 0 {
			queryBuilder = queryBuilder.Where(searchConditions)
		}
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}
