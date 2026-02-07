package auth

import (
	"context"
	"fmt"
)

// UserExists checks if a user with the given username exists in the database.
func (r *Repository) UserExists(ctx context.Context, username string) (bool, error) {
	const op = "Repository.UserExists"

	const query = `
		SELECT EXISTS (
			SELECT 1 FROM users WHERE username = $1
		);
	`

	var exists bool
	if err := r.pool.QueryRow(ctx, query, username).Scan(&exists); err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return exists, nil
}
