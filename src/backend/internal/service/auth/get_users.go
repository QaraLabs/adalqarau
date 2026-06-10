package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// GetUsers returns all users from the database.
// Requires administrator privileges.
func (s *Service) GetUsers(ctx context.Context) ([]auth.User, error) {
	const op = "auth.Service.GetUsers"

	// Get context information to check admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return nil, human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется аутентификация",
		)
	}

	// Only admins can get user list
	if !contextInfo.Roles.IsAdmin() {
		return nil, human_error.AccessDenied(
			nil,
			"Доступ запрещен: требуются права администратора",
		)
	}

	users, err := s.repo.GetAllUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return users, nil
}
