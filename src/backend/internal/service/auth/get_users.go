package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

// GetUsers returns all users from the database.
// Requires administrator privileges.
func (s *Service) GetUsers(ctx context.Context) ([]auth.User, error) {
	const op = "auth.Service.GetUsers"

	// Get context information to check admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, apperror.AccessDenied(
			err,
			apperror.ReasonAuthenticationRequired,
		)
	}

	// Only admins can get user list
	if !contextInfo.Roles.IsAdmin() {
		return nil, apperror.AccessDenied(
			nil,
			apperror.ReasonAdminRequired,
		)
	}

	users, err := s.getAllUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return users, nil
}
