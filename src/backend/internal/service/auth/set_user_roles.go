package auth

import (
	"context"
	"fmt"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// SetUserRoles sets the roles for a specific user (admin only).
func (s *Service) SetUserRoles(
	ctx context.Context,
	username string,
	roles auth.UserRoles,
) (auth.UserRoles, error) {
	const op = "auth.Service.SetUserRoles"

	// Check if the current user has admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.AccessDenied(
			err,
			human_error.MsgAccessDeniedAdminRightsRequired,
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return nil, human_error.AccessDenied(
			err,
			human_error.MsgAccessDeniedAdminRightsRequired,
		)
	}
	if username == "" {
		return nil, human_error.BadRequest(err, human_error.MsgUsernameRequired)
	}

	// Get user by username to find their ID
	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if err = s.ensureMutableUser(user); err != nil {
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

	// Set the user's roles
	err = s.setUserRoles(ctx, user.ID, roles)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return roles, nil
}
