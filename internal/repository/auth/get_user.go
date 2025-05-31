package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) GetUser(
	ctx context.Context,
	username, passwordHash string,
) (models.User, error) {
	query := `
		SELECT id, username, password, region_id, name, role_ids
		FROM users
		WHERE username = $1 AND password = $2;
	`

	var user models.User
	var regionArray pgtype.Array[int32]
	var roleArray pgtype.Array[int32]

	err := r.pool.QueryRow(ctx, query, username, passwordHash).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&regionArray,
		&user.Name,
		&roleArray,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, models.ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("failed to execute query: %w", err)
	}

	if regionArray.Valid {
		user.Regions = regionArray.Elements
	}

	// Convert role_ids array to UserRoles
	if roleArray.Valid {
		user.Roles = make(models.UserRoles, len(roleArray.Elements))
		for i, roleID := range roleArray.Elements {
			user.Roles[i] = models.UserRole(roleID)
		}
	} else {
		// Default to user role if no roles assigned
		user.Roles = models.UserRoles{models.UserRoleUser}
	}

	return user, nil
}
