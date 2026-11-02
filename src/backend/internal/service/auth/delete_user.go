package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

// DeleteUser removes a user from the system.
// Requires administrator privileges. Cannot delete own account.
func (s *Service) DeleteUser(ctx context.Context, username string) error {
	const op = "auth.Service.DeleteUser"

	// Validate username
	if strings.TrimSpace(username) == "" {
		return apperror.BadRequest(nil, apperror.ReasonUsernameRequired)
	}

	// Get context information to check admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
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
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.ensureMutableUser(targetUser); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Delete user
	err = s.repository.DeleteUser(ctx, targetUser.ID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
