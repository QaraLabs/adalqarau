package auth

import (
	"context"
	"fmt"
)

func (r *Repository) DeleteUser(ctx context.Context, userID int32) error {
	const op = "auth.Repository.DeleteUser"

	rowsAffected, err := r.queries.DeleteUser(ctx, userID)
	if err != nil {
		return fmt.Errorf("%s: exec failed: %w", op, err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: user not found", op)
	}

	return nil
}
