package auth

import (
	"context"
	"fmt"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
)

// UpdateUserName updates the display name for a user the actor is allowed to manage.
func (s *Service) UpdateUserName(
	ctx context.Context,
	username string,
	name string,
) (string, error) {
	const op = "auth.Service.UpdateUserName"

	if username == "" {
		return "", human_error.BadRequest(nil, human_error.MsgUsernameRequired)
	}
	if err := s.ensureCanAttemptManageUser(ctx); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if name == "" {
		return "", human_error.BadRequest(nil, "Новое имя обязательно")
	}

	// Get user by username to find their ID
	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	if err = s.ensureMutableUser(user); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}
	if err = s.ensureCanManageUser(ctx, user); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	// Update the user's name
	err = s.updateUserName(ctx, user.ID, name)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return name, nil
}
