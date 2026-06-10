package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/jackc/pgx/v5"
	"github.com/samber/lo"
)

func (r *Repository) GetUser(
	ctx context.Context,
	username, passwordHash string,
) (auth.User, error) {
	const op = "auth.Repository.GetUser"

	row, err := r.queries.GetUserByCredentials(ctx, db.GetUserByCredentialsParams{
		Username: username,
		Password: passwordHash,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.User{}, human_error.Unauthorized(
				fmt.Errorf("%s: %w", op, err),
				"Пользователь не найден или неверный пароль",
			)
		}
		return auth.User{}, fmt.Errorf("%s: auth.GetUser: query failed: %w", op, err)
	}

	roles := auth.UserRoles(
		lo.Map(
			row.RoleIds,
			func(roleID int32, _ int) auth.UserRole { return auth.UserRole(roleID) },
		),
	)
	roles = lo.Ternary(len(roles) == 0, auth.UserRoles{auth.UserRoleUser}, roles)

	return auth.User{
		ID:                row.ID,
		Username:          row.Username,
		Password:          row.Password,
		Regions:           region.FromInt32s(row.RegionID),
		Name:              lo.FromPtr(row.Name),
		Roles:             roles,
		TelegramConnected: row.TelegramID != nil,
	}, nil
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (auth.User, error) {
	const op = "auth.Repository.GetUserByUsername"

	row, err := r.queries.GetAuthUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.User{}, human_error.Unauthorized(
				fmt.Errorf("%s: %w", op, err),
				"Пользователь не найден",
			)
		}
		return auth.User{}, fmt.Errorf("%s: auth.GetUserByUsername: query failed: %w", op, err)
	}

	roles := auth.UserRoles(
		lo.Map(
			row.RoleIds,
			func(roleID int32, _ int) auth.UserRole { return auth.UserRole(roleID) },
		),
	)
	roles = lo.Ternary(len(roles) == 0, auth.UserRoles{auth.UserRoleUser}, roles)

	return auth.User{
		ID:                row.ID,
		Username:          row.Username,
		Password:          row.Password,
		Regions:           region.FromInt32s(row.RegionID),
		Name:              lo.FromPtr(row.Name),
		Roles:             roles,
		TelegramConnected: row.TelegramID != nil,
	}, nil
}
