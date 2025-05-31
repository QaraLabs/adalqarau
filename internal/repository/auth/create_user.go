package auth

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) CreateUser(ctx context.Context, user models.User) error {
	query := `
		INSERT INTO users (username, password, region_id, name, role_ids)
		VALUES ($1, $2, $3, $4, $5);
	`

	// Convert UserRoles to int32 array
	roleIDs := make([]int32, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = int32(role)
	}

	// If no roles specified, default to user role
	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(models.UserRoleUser)}
	}

	_, err := r.pool.Exec(
		ctx,
		query,
		user.Username,
		user.Password,
		pgtype.Array[int32]{Elements: user.Regions, Valid: true},
		user.Name,
		pgtype.Array[int32]{Elements: roleIDs, Valid: true},
	)
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	return nil
}
