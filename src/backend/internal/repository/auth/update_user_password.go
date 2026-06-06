package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *Repository) UpdateUserPassword(
	ctx context.Context,
	userID int32,
	passwordHash string,
) error {
	const op = "auth.Repository.UpdateUserPassword"

	if err := r.queries.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		Password: passwordHash,
		ID:       userID,
	}); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
