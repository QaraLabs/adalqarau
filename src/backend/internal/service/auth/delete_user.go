package auth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

// DeleteUser removes a user from the system.
// Requires administrator privileges. Cannot delete own account.
func (s *Service) DeleteUser(ctx context.Context, username string) error {
	const op = "auth.Service.DeleteUser"

	// Validate username
	if strings.TrimSpace(username) == "" {
		return human_error.BadRequest(nil, "Имя пользователя обязательно")
	}

	// Get context information to check admin privileges
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется аутентификация",
		)
	}

	// Only admins can delete users
	if !contextInfo.Roles.IsAdmin() {
		return human_error.AccessDenied(
			nil,
			"Доступ запрещен: требуются права администратора",
		)
	}

	// Prevent self-deletion
	if contextInfo.Username == username {
		return human_error.BadRequest(
			nil,
			"Нельзя удалить собственный аккаунт",
		)
	}

	// Get target user to verify it exists
	targetUser, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Invalidate all tokens for this user before deletion
	if s.tokenBlacklist != nil {
		if invalidateErr := s.tokenBlacklist.InvalidateUserTokens(
			ctx,
			int64(targetUser.ID),
			userTokenInvalidationTTL,
		); invalidateErr != nil {
			logger.Error(ctx, "Failed to invalidate user tokens before deletion",
				logger.WithError(invalidateErr),
				slog.Int64("user_id", int64(targetUser.ID)))
			// Continue with deletion even if token invalidation fails
		}
	}

	// Delete user
	err = s.repo.DeleteUser(ctx, targetUser.ID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
