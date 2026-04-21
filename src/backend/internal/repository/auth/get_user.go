package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// GetUser returns a user matching both username and password hash.
func (r *Repository) GetUser(
	ctx context.Context,
	username, passwordHash string,
) (auth.User, error) {
	const op = "Repository.GetUser"

	const query = `
		SELECT id, username, password, region_id, name, role_ids, telegram_id
		FROM users
		WHERE username = $1 AND password = $2;
	`

	var (
		user        auth.User
		regionArray pgtype.Array[int32]
		roleArray   pgtype.Array[int32]
		telegramID  pgtype.Int8
	)

	err := r.pool.QueryRow(ctx, query, username, passwordHash).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&regionArray,
		&user.Name,
		&roleArray,
		&telegramID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.User{}, human_error.Unauthorized(
				fmt.Errorf("%s: %w", op, err),
				"Пользователь не найден или неверный пароль",
			)
		}
		return auth.User{}, fmt.Errorf("auth.GetUser: query failed: %w", err)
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

	return user, nil
}

// GetUserByUsername returns a user by username only (for hybrid authentication).
func (r *Repository) GetUserByUsername(ctx context.Context, username string) (auth.User, error) {
	const op = "Repository.GetUserByUsername"

	const query = `
		SELECT id, username, password, region_id, name, role_ids, telegram_id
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
		&user.Password,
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
		return auth.User{}, fmt.Errorf("auth.GetUserByUsername: query failed: %w", err)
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

	return user, nil
}
