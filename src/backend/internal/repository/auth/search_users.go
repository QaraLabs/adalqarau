package auth

import (
	"context"
	"fmt"

	sq "github.com/Masterminds/squirrel"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/jackc/pgx/v5/pgtype"
)

// SearchUsers returns users filtered by search text and/or role.
// Search is case-insensitive and matches username or name.
// Role filter is optional (role = 0 means no filter).
func (r *Repository) SearchUsers(
	ctx context.Context,
	search string,
	role auth.UserRole,
) ([]auth.User, error) {
	const op = "auth.Repository.SearchUsers"

	builder := sq.Select("id", "username", "region_id", "name", "role_ids", "telegram_id").
		From("users").
		PlaceholderFormat(sq.Dollar).
		OrderBy("id")

	// Add search filter (case-insensitive)
	if search != "" {
		searchPattern := "%" + search + "%"
		builder = builder.Where(sq.Or{
			sq.ILike{"username": searchPattern},
			sq.ILike{"name": searchPattern},
		})
	}

	// Add role filter if specified (role > 0)
	if role > 0 {
		builder = builder.Where(sq.Expr("? = ANY(role_ids)", int32(role)))
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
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
