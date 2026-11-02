package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

// SearchUsers returns a filtered list of users (admin only).
// Supports filtering by search text (username/name) and role.
func (s *Service) SearchUsers(
	ctx context.Context,
	search string,
	role auth.UserRole,
) ([]auth.User, error) {
	const op = "auth.Service.SearchUsers"

	// Check if the current user has admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, apperror.AccessDenied(
			err,
			apperror.ReasonAdminRightsRequired,
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return nil, apperror.AccessDenied(
			nil,
			apperror.ReasonAdminRightsRequired,
		)
	}

	users, err := s.repository.SearchUsers(ctx, search, role)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return supportedUsers(users), nil
}
