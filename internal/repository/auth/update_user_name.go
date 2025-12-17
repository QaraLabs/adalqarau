package auth

import (
	"context"
	"fmt"
)

// UpdateUserName updates the display name for a specific user.
func (r *Repository) UpdateUserName(
	ctx context.Context,
	userID int32,
	name string,
) error {
	const op = "Repository.UpdateUserName"

	if name == "" {
		return fmt.Errorf("%s: name cannot be empty", op)
	}

	const query = `
		UPDATE users
		SET name = $2
		WHERE id = $1;
	`

	if _, err := r.pool.Exec(ctx, query, userID, name); err != nil {
		return fmt.Errorf("%s: failed to update name for user %d: %w", op, userID, err)
	}

	return nil
}
