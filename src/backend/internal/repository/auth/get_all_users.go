package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/samber/lo"
)

func (r *Repository) GetAllUsers(ctx context.Context) ([]auth.User, error) {
	const op = "auth.Repository.GetAllUsers"

	rows, err := r.queries.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: query failed: %w", op, err)
	}

	users := make([]auth.User, 0, len(rows))
	for _, row := range rows {
		roles := auth.UserRoles(lo.Map(row.RoleIds, func(roleID int32, _ int) auth.UserRole {
			return auth.UserRole(roleID)
		}))
		if len(roles) == 0 {
			roles = auth.UserRoles{auth.UserRoleUser}
		}

		users = append(users, auth.User{
			ID:                row.ID,
			Username:          row.Username,
			Regions:           region.FromInt32s(row.RegionID),
			Name:              lo.FromPtr(row.Name),
			Roles:             roles,
			TelegramConnected: row.TelegramID != nil,
		})
	}

	return users, nil
}
