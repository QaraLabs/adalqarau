package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// SetUserRoles sets the roles for a user the actor is allowed to manage.
func (s *Service) SetUserRoles(
	ctx context.Context,
	username string,
	roles auth.UserRoles,
) (auth.UserRoles, error) {
	const op = "auth.Service.SetUserRoles"

	if username == "" {
		return nil, human_error.BadRequest(nil, human_error.MsgUsernameRequired)
	}
	if err := s.ensureCanAttemptManageUser(ctx); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// Get user by username to find their ID
	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if err = s.ensureMutableUser(user); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if err = s.ensureCanManageUser(ctx, user); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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
