package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/samber/lo"
)

func (r *Repository) AddUserRole(ctx context.Context, userID int32, role auth.UserRole) error {
	const op = "auth.Repository.AddUserRole"

	if err := r.queries.AddUserRole(ctx, db.AddUserRoleParams{
		ID:     userID,
		RoleID: int32(role),
	}); err != nil {
		return fmt.Errorf("%s: failed to add role %v to user %d: %w", op, role, userID, err)
	}

	return nil
}

func (r *Repository) RemoveUserRole(ctx context.Context, userID int32, role auth.UserRole) error {
	const op = "auth.Repository.RemoveUserRole"

	if err := r.queries.RemoveUserRole(ctx, db.RemoveUserRoleParams{
		ID:     userID,
		RoleID: int32(role),
	}); err != nil {
		return fmt.Errorf("%s: failed to remove role %v from user %d: %w", op, role, userID, err)
	}

	return nil
}

func (r *Repository) GetUserRoles(ctx context.Context, userID int32) (auth.UserRoles, error) {
	const op = "auth.Repository.GetUserRoles"

	roleIDs, err := r.queries.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get roles for user %d: %w", op, userID, err)
	}

	if len(roleIDs) == 0 {
		return auth.UserRoles{auth.UserRoleUser}, nil
	}

	return auth.UserRoles(lo.Map(roleIDs, func(roleID int32, _ int) auth.UserRole {
		return auth.UserRole(roleID)
	})), nil
}

func (r *Repository) SetUserRoles(ctx context.Context, userID int32, roles auth.UserRoles) error {
	const op = "auth.Repository.SetUserRoles"

	roleIDs := lo.Map(roles, func(role auth.UserRole, _ int) int32 { return int32(role) })

	if len(roleIDs) == 0 {
		roleIDs = []int32{int32(auth.UserRoleUser)}
	}

	if err := r.queries.SetUserRoles(ctx, db.SetUserRolesParams{
		ID:      userID,
		RoleIds: roleIDs,
	}); err != nil {
		return fmt.Errorf("%s: failed to set roles for user %d: %w", op, userID, err)
	}

	return nil
}
