package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *ContractRepository) GetContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	query := `
        SELECT
            id,
            last_id,
            first_id,
            contract_sum_diff_percent,
            contract_sum_wnds_diff_percent,
            fakt_sum_diff_percent,
            fakt_sum_wnds_diff_percent,
            calculated_at,
            customer_bin,
            supplier_bin
        FROM contract_diffs
        WHERE customer_bin = $1 AND is_deleted = false
        ORDER BY calculated_at DESC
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
			&diff.CustomerBIN,
			&diff.SupplierBIN,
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

func (r *ContractRepository) GetContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	query := `
        SELECT
            id,
            last_id,
            first_id,
            contract_sum_diff_percent,
            contract_sum_wnds_diff_percent,
            fakt_sum_diff_percent,
            fakt_sum_wnds_diff_percent,
            calculated_at,
            customer_bin,
            supplier_bin
        FROM contract_diffs
        WHERE supplier_bin = $1 AND is_deleted = false
        ORDER BY calculated_at DESC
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
			&diff.CustomerBIN,
			&diff.SupplierBIN,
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
