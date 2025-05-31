package auth

import (
	"context"
	"errors"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetUserRoles sets the roles for a specific user (admin only).
func (s *Service) SetUserRoles(
	ctx context.Context,
	username string,
	roles models.UserRoles,
) (models.UserRoles, error) {
	// Check if the current user has admin privileges
	contextInfo, err := tools.GetContextInfo(ctx)
	if err != nil {
		return nil, status.Errorf(
			codes.PermissionDenied,
			"Authentication required to set user roles",
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return nil, status.Errorf(
			codes.PermissionDenied,
			"Only administrators can set user roles",
		)
	}

	if username == "" {
		return nil, status.Errorf(
			codes.InvalidArgument,
			"Username is required",
		)
	}

	// Get user by username to find their ID
	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			return nil, status.Errorf(
				codes.NotFound,
				"User not found",
			)
		}
		return nil, status.Errorf(
			codes.Internal,
			"Failed to get user: %v",
			err,
		)
	}

	// If no roles specified, default to user role
	if len(roles) == 0 {
		roles = models.UserRoles{models.UserRoleUser}
	}

	// Set the user's roles
	err = s.repo.SetUserRoles(ctx, user.ID, roles)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"Failed to set user roles: %v",
			err,
		)
	}

	return roles, nil
}
