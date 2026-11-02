package auth

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
)

// SetUserRoles sets the roles for a user the actor is allowed to manage.
func (s *Service) SetUserRoles(
	ctx context.Context,
	username string,
	roles auth.UserRoles,
) (auth.UserRoles, error) {
	if username == "" {
		return nil, apperror.BadRequest(nil, apperror.ReasonUsernameRequired)
	}
	if err := s.ensureCanAttemptManageUser(ctx); err != nil {
		return nil, err
	}

	// Get user by username to find their ID
	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if err = s.ensureMutableUser(user); err != nil {
		return nil, err
	}
	if err = s.ensureCanManageUser(ctx, user); err != nil {
		return nil, err
	}

	// If no roles specified, default to user role
	if len(roles) == 0 {
		roles = auth.UserRoles{auth.UserRoleUser}
	}

	// Set the user's roles
	err = s.repository.SetUserRoles(ctx, user.ID, roles)
	if err != nil {
		return nil, err
	}

	return roles, nil
}
