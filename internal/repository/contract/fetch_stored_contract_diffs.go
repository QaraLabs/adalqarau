package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
	sq "github.com/Masterminds/squirrel"
)

func (r *Repository) FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ContractDiff, error) {
	queryBuilder := sq.Select(
		"cd.id",
		"cd.last_id",
		"cd.first_id",
		"cd.contract_sum_diff_percent",
		"cd.contract_sum_wnds_diff_percent",
		"cd.fakt_sum_diff_percent",
		"cd.fakt_sum_wnds_diff_percent",
		"cd.calculated_at",
		"cd.customer_bin",
		"cd.supplier_bin",
		"c_first.contract_sum AS first_contract_sum",
		"c_last.contract_sum AS last_contract_sum",
		"c_first.fakt_sum AS first_fakt_sum",
		"c_last.fakt_sum AS last_fakt_sum",
	).From("contract_diffs AS cd").
		LeftJoin("contracts AS c_first ON cd.first_id = c_first.id").
		LeftJoin("contracts AS c_last ON cd.last_id = c_last.id").
		Where("cd.is_deleted = false")

	for _, criterion := range sortCriteria {
		queryBuilder = queryBuilder.OrderBy(criterion)
	}

	queryBuilder = queryBuilder.Limit(uint64(limit)).Offset(uint64(offset))

	return r.fetchContractDiffs(ctx, queryBuilder)
}

func (r *Repository) GetAllContractDiffs(ctx context.Context) ([]models.ContractDiff, error) {
	queryBuilder := sq.Select(
		"cd.id",
		"cd.last_id",
		"cd.first_id",
		"cd.contract_sum_diff_percent",
		"cd.contract_sum_wnds_diff_percent",
		"cd.fakt_sum_diff_percent",
		"cd.fakt_sum_wnds_diff_percent",
		"cd.calculated_at",
		"cd.customer_bin",
		"cd.supplier_bin",
		"c_first.contract_sum AS first_contract_sum",
		"c_last.contract_sum AS last_contract_sum",
		"c_first.fakt_sum AS first_fakt_sum",
		"c_last.fakt_sum AS last_fakt_sum",
	).From("contract_diffs AS cd").
		LeftJoin("contracts AS c_first ON cd.first_id = c_first.id").
		LeftJoin("contracts AS c_last ON cd.last_id = c_last.id").
		Where("cd.is_deleted = false")

	return r.fetchContractDiffs(ctx, queryBuilder)
}

func (r *Repository) fetchContractDiffs(ctx context.Context, queryBuilder sq.SelectBuilder) ([]models.ContractDiff, error) {
	query, args, err := queryBuilder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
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
			&contractDiff.ContractSumWndsDiffPercent,
			&contractDiff.FaktSumDiffPercent,
			&contractDiff.FaktSumWndsDiffPercent,
			&contractDiff.CalculatedAt,
			&contractDiff.CustomerBIN,
			&contractDiff.SupplierBIN,
			&contractDiff.FirstContractSum,
			&contractDiff.LastContractSum,
			&contractDiff.FirstFaktSum,
			&contractDiff.LastFaktSum,
		)
		if err != nil {
			return nil, err
		}
		contractDiffs = append(contractDiffs, contractDiff)
	}

	return contractDiffs, nil
}
