package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/samber/lo"
)

func (r *Repository) CreateUser(ctx context.Context, user auth.User) error {
	const op = "auth.Repository.CreateUser"

	roleIDs := lo.Map(user.Roles, func(role auth.UserRole, _ int) int32 { return int32(role) })

	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(auth.UserRoleUser)}
	}

	if err := r.queries.CreateUser(ctx, db.CreateUserParams{
		Username: user.Username,
		Password: user.Password,
		RegionID: user.Regions.ToInt32s(),
		Name:     &user.Name,
		RoleIds:  roleIDs,
	}); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
