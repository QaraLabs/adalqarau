package contract

import (
	"context"
)

// ContractExists checks if a contract with the given ID exists in the database.
func (r *Repository) ContractExists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM contracts WHERE id = $1)`
	err := r.pool.QueryRow(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// GetExistingContractIDsInRange returns all contract IDs that exist in the database within the given range.
func (r *Repository) GetExistingContractIDsInRange(
	ctx context.Context,
	startID, endID int64,
) (map[int64]struct{}, error) {
	query := `SELECT id FROM contracts WHERE id >= $1 AND id < $2`
	rows, err := r.pool.Query(ctx, query, startID, endID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	existingIDs := make(map[int64]struct{})
	for rows.Next() {
		var id int64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		existingIDs[id] = struct{}{}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return existingIDs, nil
}
