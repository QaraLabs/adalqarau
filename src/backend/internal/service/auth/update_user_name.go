package auth

import (
	"context"
	"fmt"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// UpdateUserName updates the display name for a specific user (admin only).
func (s *Service) UpdateUserName(
	ctx context.Context,
	username string,
	name string,
) (string, error) {
	const op = "auth.Service.UpdateUserName"

	// Check if the current user has admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return "", human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if !contextInfo.Roles.IsAdmin() {
		return "", human_error.AccessDenied(
			nil,
			"Доступ запрещен: требуется администраторские права",
		)
	}

	if username == "" {
		return "", human_error.BadRequest(nil, "Имя пользователя обязательно")
	}

	if name == "" {
		return "", human_error.BadRequest(nil, "Новое имя обязательно")
	}

	// Get user by username to find their ID
	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	// Update the user's name
	err = s.repo.UpdateUserName(ctx, user.ID, name)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return name, nil
}
