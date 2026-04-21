package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/jackc/pgx/v5/pgtype"
)

// GetAllUsers returns all users from the database.
func (r *Repository) GetAllUsers(ctx context.Context) ([]auth.User, error) {
	const op = "Repository.GetAllUsers"

	const query = `
		SELECT id, username, region_id, name, role_ids, telegram_id
		FROM users
		ORDER BY id;
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}
	defer rows.Close()

	var users []auth.User

	for rows.Next() {
		var (
			user        auth.User
			regionArray pgtype.Array[int32]
			roleArray   pgtype.Array[int32]
			telegramID  pgtype.Int8
		)

		scanErr := rows.Scan(
			&user.ID,
			&user.Username,
			&regionArray,
			&user.Name,
			&roleArray,
			&telegramID,
		)
		if scanErr != nil {
			return nil, fmt.Errorf("%s: scan failed: %w", op, scanErr)
		}

		if regionArray.Valid {
			user.Regions = region.FromInt32s(regionArray.Elements)
		}

		if roleArray.Valid {
			user.Roles = make(auth.UserRoles, len(roleArray.Elements))
			for i, roleID := range roleArray.Elements {
				user.Roles[i] = auth.UserRole(roleID)
			}
		} else {
			user.Roles = auth.UserRoles{auth.UserRoleUser}
		}

		user.TelegramConnected = telegramID.Valid

		users = append(users, user)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, fmt.Errorf("%s: rows error: %w", op, rowsErr)
	}

	return users, nil
}
