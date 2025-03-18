package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) GetContractDiffs(ctx context.Context, filter models.GetIndicatorFilter) ([]models.ContractDiff, error) {
	queryBuilder := sq.Select(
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
	).From("contract_diffs AS cd").
		LeftJoin("contracts AS c_first ON cd.first_id = c_first.id").
		LeftJoin("contracts AS c_last ON cd.last_id = c_last.id")

	if !filter.Hidden {
		queryBuilder = queryBuilder.Where(sq.Eq{"cd.status": models.InReview})
	}

	if len(filter.Regions) > 0 {
		queryBuilder = queryBuilder.Where(sq.Eq{"cd.region_id": filter.Regions})
	}

	if filter.Year != 0 {
		queryBuilder = queryBuilder.Where(sq.Eq{"cd.year": filter.Year})
	}

	if filter.FaktTradeMethod != "" {
		queryBuilder = queryBuilder.Where(sq.Eq{"cd.fakt_trade_name": filter.FaktTradeMethod})
	}

	if !filter.IsFetchAll {
		if !filter.SearchText.IsEmpty() {
			queryBuilder = queryBuilder.Where(sq.And{
				sq.ILike{"cd.customer_bin": filter.SearchText.Customer + "%"},
				sq.ILike{"cd.supplier_bin": filter.SearchText.Supplier + "%"},
				sq.ILike{"CAST(cd.id AS TEXT)": filter.SearchText.ID + "%"},
			})
		}
		for _, criterion := range filter.SortCriteria {
			queryBuilder = queryBuilder.OrderBy(criterion)
		}

		queryBuilder = queryBuilder.Limit(uint64(filter.Limit)).Offset(uint64(filter.Offset))
	}

	return r.fetchContractDiffs(ctx, queryBuilder)
}

func (r *Repository) fetchContractDiffs(ctx context.Context, queryBuilder sq.SelectBuilder) ([]models.ContractDiff, error) {
	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contractDiffs []models.ContractDiff
	for rows.Next() {
		var contractDiff models.ContractDiff
		err := rows.Scan(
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
		)
		if err != nil {
			return nil, err
		}
		contractDiffs = append(contractDiffs, contractDiff)
	}

	return contractDiffs, nil
}

func (r *Repository) GetContractDiffByRootId(ctx context.Context, rootContractId int64) (*models.ContractDiff, error) {
	queryBuilder := sq.Select(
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
		Where(sq.Eq{"cd.first_id": rootContractId, "cd.status": models.InReview}).
		Limit(1)

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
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
		return nil, err
	}

	return &contractDiff, nil
}

func (r *Repository) GetContractsByRootId(ctx context.Context, rootContractId int64) ([]models.Contract, error) {
	queryBuilder := sq.Select(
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
		Where(sq.Eq{"c.root_id": rootContractId}).
		OrderBy("c.id")

	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []models.Contract
	for rows.Next() {
		var contract models.Contract
		err := rows.Scan(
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
			return nil, err
		}
		contracts = append(contracts, contract)
	}

	return contracts, nil
}

func (r *Repository) GetAvailableYears(ctx context.Context) ([]int32, error) {
	queryBuilder := sq.Select("DISTINCT year").From("contract_diffs").OrderBy("year ASC")
	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var years []int32
	for rows.Next() {
		var year int32
		err := rows.Scan(&year)
		if err != nil {
			return nil, err
		}
		years = append(years, year)
	}

	return years, nil
}

func (r *Repository) GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	queryBuilder := sq.Select("DISTINCT fakt_trade_name").From("contract_diffs").
		Where(sq.NotEq{"fakt_trade_name": ""}).OrderBy("fakt_trade_name ASC")
	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var faktTradeNames []string
	for rows.Next() {
		var faktTradeName string
		err := rows.Scan(&faktTradeName)
		if err != nil {
			return nil, err
		}
		faktTradeNames = append(faktTradeNames, faktTradeName)
	}

	return faktTradeNames, nil
}
