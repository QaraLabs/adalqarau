package contract_diff

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/Masterminds/squirrel"
)

func (r *Repository) GetContractDiffs(
	ctx context.Context,
	filter models.GetIndicatorFilter,
) ([]models.ContractDiff, error) {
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
		"c_last.crdate::text AS last_contract_date",
		"STRING_AGG(DISTINCT COALESCE(c_all.id::text, '') || ':' || COALESCE(c_all.crdate::text, ''), ',' ORDER BY c_all.id::text || ':' || c_all.crdate::text) AS all_contract_dates",
	).From("contract_diffs AS cd").
		LeftJoin("contracts AS c_first ON cd.first_id = c_first.id").
		LeftJoin("contracts AS c_last ON cd.last_id = c_last.id").
		LeftJoin("contracts AS c_all ON c_all.root_id = c_first.id")

	if !filter.Hidden {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.status": models.InReview})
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

	queryBuilder = queryBuilder.GroupBy(
		"cd.id", "cd.last_id", "cd.first_id", "cd.contract_sum_diff_percent",
		"cd.fakt_sum_diff_percent", "cd.fakt_trade_name", "cd.customer_bin",
		"cd.supplier_bin", "cd.contract_count", "c_first.contract_sum",
		"c_last.contract_sum", "c_first.fakt_sum", "c_last.fakt_sum",
		"cd.status", "cd.reason", "c_last.crdate",
	)

	if !filter.IsFetchAll {
		if !filter.SearchText.IsEmpty() {
			queryBuilder = queryBuilder.Having(squirrel.And{
				squirrel.ILike{"cd.customer_bin": filter.SearchText.Customer + "%"},
				squirrel.ILike{"cd.supplier_bin": filter.SearchText.Supplier + "%"},
				squirrel.ILike{"CAST(cd.id AS TEXT)": filter.SearchText.ID + "%"},
			})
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
) ([]models.ContractDiff, error) {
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

	var contractDiffs []models.ContractDiff
	for rows.Next() {
		var contractDiff models.ContractDiff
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
			&contractDiff.LastContractDate,
			&contractDiff.AllContractDates,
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
) (*models.ContractDiff, error) {
	const op = "Repository.GetContractDiffByRootID"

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
		Where(squirrel.Eq{"cd.first_id": rootContractID, "cd.status": models.InReview}).
		Limit(1)

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	row := r.pool.QueryRow(ctx, query, args...)

	var contractDiff models.ContractDiff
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
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &contractDiff, nil
}

func (r *Repository) GetContractsByRootID(
	ctx context.Context,
	rootContractID int64,
) ([]models.Contract, error) {
	const op = "Repository.GetContractsByRootID"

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
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var contracts []models.Contract
	for rows.Next() {
		var contract models.Contract
		err = rows.Scan(
			&contract.ID,
			&contract.ContractSum,
			&contract.FaktSum,
			&contract.FaktTradeName,
			&contract.RootID,
			&contract.ParentID,
			&contract.CustomerBIN,
			&contract.SupplierBIN,
			&contract.CrDate,
			&contract.LastUpdateDate,
			&contract.FinYear,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		contracts = append(contracts, contract)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	const op = "Repository.GetAvailableYears"

	queryBuilder := squirrel.Select("DISTINCT year").From("contract_diffs").OrderBy("year ASC")

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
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

	queryBuilder := squirrel.Select("DISTINCT fakt_trade_name").
		From("contract_diffs").
		Where(squirrel.NotEq{"fakt_trade_name": ""}).
		OrderBy("fakt_trade_name ASC")

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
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
	filter models.GetIndicatorFilter,
) (int64, error) {
	queryBuilder := squirrel.Select("COUNT(*)").
		From("contract_diffs AS cd")

	if !filter.Hidden {
		queryBuilder = queryBuilder.Where(squirrel.Eq{"cd.status": models.InReview})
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
		queryBuilder = queryBuilder.Where(squirrel.And{
			squirrel.ILike{"cd.customer_bin": filter.SearchText.Customer + "%"},
			squirrel.ILike{"cd.supplier_bin": filter.SearchText.Supplier + "%"},
			squirrel.ILike{"CAST(cd.id AS TEXT)": filter.SearchText.ID + "%"},
		})
	}

	query, args, err := queryBuilder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return 0, err
	}

	var count int64
	err = r.pool.QueryRow(ctx, query, args...).Scan(&count)
	return count, err
}
