package contract

import (
	"context"

	"github.com/RomanVassilchenko/DACA/internal/models"
)

func (r *ContractRepository) GetContractDiffByID(ctx context.Context, id int64) (models.ContractDiff, error) {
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
        WHERE id = $1
    `

	var diff models.ContractDiff
	err := r.db.QueryRowContext(ctx, query, id).Scan(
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
		return diff, err
	}

	return diff, nil
}
