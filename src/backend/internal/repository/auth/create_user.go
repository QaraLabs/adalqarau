package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
)

// CreateUser inserts a new user into the database.
func (r *Repository) CreateUser(ctx context.Context, user auth.User) error {
	const op = "Repository.CreateUser"

	const query = `
		INSERT INTO users (username, password, region_id, name, role_ids)
		VALUES ($1, $2, $3, $4, $5);
	`

	// Convert roles to int32 slice
	roleIDs := make([]int32, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = int32(role)
	}

	// Default to "user" role if none provided
	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(auth.UserRoleUser)}
	}

	regionIDs := user.Regions.ToInt32s()

	_, err := r.pool.Exec(
		ctx,
		query,
		user.Username,
		user.Password,
		regionIDs,
		user.Name,
		roleIDs,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
