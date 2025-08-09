package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/region"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgtype"
)

// GetUserByUsername retrieves user information by username (no password check).
func (r *Repository) GetUserByUsername(ctx context.Context, username string) (auth.User, error) {
	const op = "Repository.GetUserByUsername"

	const query = `
		SELECT id, username, region_id, name, role_ids, telegram_id
		FROM users
		WHERE username = $1;
	`

	var (
		user        auth.User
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
			return auth.User{}, human_error.Unauthorized(
				fmt.Errorf("%s: %w", op, err),
				"Пользователь не найден",
			)
		}
		return auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	if regionArray.Valid {
		user.Regions = region.FromInt32s(regionArray.Elements)
	}

	switch {
	case roleArray.Valid:
		user.Roles = make(auth.UserRoles, len(roleArray.Elements))
		for i, roleID := range roleArray.Elements {
			user.Roles[i] = auth.UserRole(roleID)
		}
	default:
		user.Roles = auth.UserRoles{auth.UserRoleUser}
	}

	// Remove sensitive info
	user.Password = ""
	user.TelegramConnected = telegramID.Valid

	return user, nil
}
