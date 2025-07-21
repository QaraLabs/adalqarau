package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgtype"
)

// GetUser returns a user matching both username and password hash.
func (r *Repository) GetUser(
	ctx context.Context,
	username, passwordHash string,
) (models.User, error) {
	const op = "Repository.GetUser"

	const query = `
		SELECT id, username, password, region_id, name, role_ids, telegram_id
		FROM users
		WHERE username = $1 AND password = $2;
	`

	var (
		user        models.User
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
			return models.User{}, human_error.Unauthorized(
				fmt.Errorf("%s: %w", op, err),
				"Пользователь не найден или неверный пароль",
			)
		}
		return models.User{}, fmt.Errorf("auth.GetUser: query failed: %w", err)
	}

	if regionArray.Valid {
		user.Regions = regionArray.Elements
	}

	if roleArray.Valid {
		user.Roles = make(models.UserRoles, len(roleArray.Elements))
		for i, roleID := range roleArray.Elements {
			user.Roles[i] = models.UserRole(roleID)
		}
	} else {
		user.Roles = models.UserRoles{models.UserRoleUser}
	}

	user.TelegramConnected = telegramID.Valid

	return user, nil
}
