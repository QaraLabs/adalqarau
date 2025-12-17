package auth

import (
	"context"
	"fmt"
)

// DeleteUser removes a user from the database by user ID.
func (r *Repository) DeleteUser(ctx context.Context, userID int32) error {
	const op = "Repository.DeleteUser"

	const query = `DELETE FROM users WHERE id = $1;`

	result, err := r.pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("%s: exec failed: %w", op, err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("%s: user not found", op)
	}

	return nil
}
