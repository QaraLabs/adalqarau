package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *ContractRepository) FetchContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	query := `
        SELECT cd.id, cd.last_id, cd.first_id, cd.contract_sum_diff_percent, cd.contract_sum_wnds_diff_percent,
               cd.fakt_sum_diff_percent, cd.fakt_sum_wnds_diff_percent, cd.calculated_at
        FROM contract_diffs cd
        JOIN contracts c_last ON c_last.id = cd.last_id
        WHERE c_last.customer_bin = $1
        AND cd.is_deleted = false;
    `
	rows, err := r.db.QueryContext(ctx, query, customerBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contractDiffs []models.ContractDiff
	for rows.Next() {
		var diff models.ContractDiff
		err := rows.Scan(
			&diff.ID,
			&diff.LastID,
			&diff.FirstID,
			&diff.ContractSumDiffPercent,
			&diff.ContractSumWndsDiffPercent,
			&diff.FaktSumDiffPercent,
			&diff.FaktSumWndsDiffPercent,
			&diff.CalculatedAt,
		)
		if err != nil {
			return nil, err
		}
		contractDiffs = append(contractDiffs, diff)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contractDiffs, nil
}

func (r *ContractRepository) FetchContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	query := `
        SELECT cd.id, cd.last_id, cd.first_id, cd.contract_sum_diff_percent, cd.contract_sum_wnds_diff_percent,
               cd.fakt_sum_diff_percent, cd.fakt_sum_wnds_diff_percent, cd.calculated_at
        FROM contract_diffs cd
        JOIN contracts c_last ON c_last.id = cd.last_id
        WHERE c_last.supplier_bin = $1
        AND cd.is_deleted = false;
    `
	rows, err := r.db.QueryContext(ctx, query, supplierBIN)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contractDiffs []models.ContractDiff
	for rows.Next() {
		var diff models.ContractDiff
		err := rows.Scan(
			&diff.ID,
			&diff.LastID,
			&diff.FirstID,
			&diff.ContractSumDiffPercent,
			&diff.ContractSumWndsDiffPercent,
			&diff.FaktSumDiffPercent,
			&diff.FaktSumWndsDiffPercent,
			&diff.CalculatedAt,
		)
		if err != nil {
			return nil, err
		}
		contractDiffs = append(contractDiffs, diff)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return contractDiffs, nil
}
