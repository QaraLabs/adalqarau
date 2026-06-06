package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

func (r *Repository) UpdateUserName(
	ctx context.Context,
	userID int32,
	name string,
) error {
	const op = "auth.Repository.UpdateUserName"

	if name == "" {
		return fmt.Errorf("%s: name cannot be empty", op)
	}

	if err := r.queries.UpdateUserName(ctx, db.UpdateUserNameParams{
		ID:   userID,
		Name: &name,
	}); err != nil {
		return fmt.Errorf("%s: failed to update name for user %d: %w", op, userID, err)
	}

	return nil
}
