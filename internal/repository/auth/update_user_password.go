package auth

import (
	"context"
	"fmt"
)

func (r *Repository) UpdateUserPassword(
	ctx context.Context,
	userID int32,
	passwordHash string,
) error {
	const op = "UpdateUserPassword"

	query := `UPDATE users SET password = $1 WHERE id = $2`

	_, err := r.pool.Exec(ctx, query, passwordHash, userID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
