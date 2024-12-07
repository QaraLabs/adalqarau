package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (r *Repository) FetchContractDiffsByCustomer(ctx context.Context, customerBIN string) ([]models.ContractDiff, error) {
	return r.FetchContractDiffs(ctx, "customer_bin", customerBIN)
}

func (r *Repository) FetchContractDiffsBySupplier(ctx context.Context, supplierBIN string) ([]models.ContractDiff, error) {
	return r.FetchContractDiffs(ctx, "supplier_bin", supplierBIN)
}

func (r *Repository) FetchContractDiffs(ctx context.Context, binColumn, binValue string) ([]models.ContractDiff, error) {
	query := `
        SELECT cd.id, cd.last_id, cd.first_id, cd.contract_sum_diff_percent, cd.contract_sum_wnds_diff_percent,
               cd.fakt_sum_diff_percent, cd.fakt_sum_wnds_diff_percent, cd.calculated_at, customer_bin, supplier_bin,
        FROM contract_diffs cd
        JOIN contracts c_last ON c_last.id = cd.last_id
        WHERE c_last.` + binColumn + ` = $1
        AND cd.is_deleted = false;
    `

	rows, err := r.db.QueryContext(ctx, query, binValue)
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
