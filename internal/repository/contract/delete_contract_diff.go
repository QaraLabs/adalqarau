package contract

import "context"

func (r *ContractRepository) DeleteContractDiff(ctx context.Context, id int64) error {
	query := `
        UPDATE contract_diffs
				SET is_deleted = true
        WHERE id = $1
    `
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
