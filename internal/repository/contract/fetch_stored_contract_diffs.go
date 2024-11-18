package contract

import (
	"context"

	sq "github.com/Masterminds/squirrel"
	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *ContractRepository) FetchStoredContractDiffs(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.ContractDiff, error) {
	queryBuilder := sq.Select(
		"id",
		"last_id",
		"first_id",
		"contract_sum_diff_percent",
		"contract_sum_wnds_diff_percent",
		"fakt_sum_diff_percent",
		"fakt_sum_wnds_diff_percent",
		"calculated_at",
		"customer_bin",
		"supplier_bin",
	).From("contract_diffs").Where("is_deleted = false")

	for _, criterion := range sortCriteria {
		queryBuilder = queryBuilder.OrderBy(criterion)
	}

	queryBuilder = queryBuilder.Limit(uint64(limit)).Offset(uint64(offset))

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
		)
		if err != nil {
			return nil, err
		}
		contractDiffs = append(contractDiffs, contractDiff)
	}

	return contractDiffs, nil
}
