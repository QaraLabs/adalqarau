package repository

import "context"

func (r *Repository) DeleteProblematicContract(ctx context.Context, id int64) error {
	query := `
        UPDATE problematic_contracts
        SET is_deleted = true
				WHERE id = $1
    `
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
