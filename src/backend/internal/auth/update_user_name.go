package auth

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
)

// UpdateUserName updates the display name for a user the actor is allowed to manage.
func (s *Service) UpdateUserName(
	ctx context.Context,
	username string,
	name string,
) (string, error) {
	const op = "auth.Service.UpdateUserName"

	if username == "" {
		return "", apperror.BadRequest(nil, apperror.ReasonUsernameRequired)
	}
	if err := s.ensureCanAttemptManageUser(ctx); err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	if name == "" {
		return "", apperror.BadRequest(nil, apperror.ReasonNewNameRequired)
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
	err = s.repository.UpdateUserName(ctx, user.ID, name)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return name, nil
}
