package auth

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/tools/context_info"

	"github.com/DACA-Project/daca-api/internal/model/auth"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

// SetUserRoles sets the roles for a specific user (admin only).
func (s *Service) SetUserRoles(
	ctx context.Context,
	username string,
	roles auth.UserRoles,
) (auth.UserRoles, error) {
	const op = "Service.SetUserRoles"

	// Check if the current user has admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return nil, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}
	if username == "" {
		return nil, human_error.BadRequest(err, "Имя пользователя обязательно")
	}

	// Get user by username to find their ID
	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Prevent admin from modifying their own roles (self-lockout protection)
	if contextInfo.Username == username {
		return nil, human_error.BadRequest(
			fmt.Errorf("%s: cannot modify own roles", op),
			"Невозможно изменить собственные роли",
		)
	}

	// If no roles specified, default to user role
	if len(roles) == 0 {
		roles = auth.UserRoles{auth.UserRoleUser}
	}

	// Validate that admin is not trying to delegate admin role
	// (only super admin or initial setup can create admins)
	for _, role := range roles {
		if role == auth.UserRoleAdmin {
			return nil, human_error.AccessDenied(
				fmt.Errorf("%s: cannot delegate admin role", op),
				"Доступ запрещен: делегирование роли администратора запрещено",
			)
		}
	}

	// Set the user's roles
	err = s.repo.SetUserRoles(ctx, user.ID, roles)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return roles, nil
}
