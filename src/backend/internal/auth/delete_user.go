package auth

import (
	"context"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
)

// DeleteUser removes a user from the system.
// Requires administrator privileges. Cannot delete own account.
func (s *Service) DeleteUser(ctx context.Context, username string) error {
	// Validate username
	if strings.TrimSpace(username) == "" {
		return apperror.BadRequest(nil, apperror.ReasonUsernameRequired)
	}

	// Get context information to check admin privileges
	contextInfo, err := authctx.GetContextInfo(ctx)
	if err != nil {
		return apperror.AccessDenied(
			err,
			apperror.ReasonAuthenticationRequired,
		)
	}

	// Only admins can delete users
	if !contextInfo.Roles.IsAdmin() {
		return apperror.AccessDenied(
			nil,
			apperror.ReasonAdminRequired,
		)
	}

	// Prevent self-deletion
	if contextInfo.Username == username {
		return apperror.BadRequest(
			nil,
			apperror.ReasonSelfDeletionForbidden,
		)
	}

	// Get target user to verify it exists
	targetUser, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return err
	}
	if err = s.ensureMutableUser(targetUser); err != nil {
		return err
	}

	// Delete user
	err = s.repository.DeleteUser(ctx, targetUser.ID)
	if err != nil {
		return err
	}

	return nil
}
