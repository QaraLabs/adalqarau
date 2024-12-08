package contract_diff

import "context"

func (r *Repository) DeleteContractDiff(ctx context.Context, id int64) error {
	query := `
        UPDATE contract_diffs
				SET is_deleted = true
        WHERE id = $1
    `
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
