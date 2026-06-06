package auth

import (
	"context"
	"fmt"
)

func (r *Repository) UserExists(ctx context.Context, username string) (bool, error) {
	const op = "auth.Repository.UserExists"

	exists, err := r.queries.UserExists(ctx, username)
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return exists, nil
}
