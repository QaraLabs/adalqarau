package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgtype"
)

// GetUserByUsername retrieves user information by username (no password check).
func (r *Repository) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	const query = `
		SELECT id, username, password, region_id, name, role_ids
		FROM users
		WHERE username = $1;
	`

	var (
		user        models.User
		regionArray pgtype.Array[int32]
		roleArray   pgtype.Array[int32]
	)

	err := r.pool.QueryRow(ctx, query, username).Scan(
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
		return models.User{}, fmt.Errorf("auth.GetUserByUsername: query failed: %w", err)
	}

	if regionArray.Valid {
		user.Regions = regionArray.Elements
	}

	switch {
	case roleArray.Valid:
		user.Roles = make(models.UserRoles, len(roleArray.Elements))
		for i, roleID := range roleArray.Elements {
			user.Roles[i] = models.UserRole(roleID)
		}
	default:
		user.Roles = models.UserRoles{models.UserRoleUser}
	}

	// Remove sensitive info
	user.Password = ""

	return user, nil
}
