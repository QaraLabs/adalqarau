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
		SELECT id, username, region_id, name, role_ids, telegram_id
		FROM users
		WHERE username = $1;
	`

	var (
		user        models.User
		regionArray pgtype.Array[int32]
		roleArray   pgtype.Array[int32]
		telegramID  pgtype.Int8
	)

	err := r.pool.QueryRow(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&regionArray,
		&user.Name,
		&roleArray,
		&telegramID,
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
	user.TelegramConnected = telegramID.Valid

	return user, nil
}
