package auth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/password"
)

// AdminChangePassword allows administrators to change any user's password.
// Does not require the user's current password.
func (s *Service) AdminChangePassword(
	ctx context.Context,
	username string,
	newPassword string,
) error {
	const (
		op                = "auth.Service.AdminChangePassword"
		minPasswordLength = 12
	)

	// Validate new password length
	if len(strings.TrimSpace(newPassword)) < minPasswordLength {
		return human_error.BadRequest(nil, "Новый пароль должен содержать минимум 12 символов")
	}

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

	// Only admins can change other users' passwords
	if !contextInfo.Roles.IsAdmin() {
		return human_error.AccessDenied(
			nil,
			"Доступ запрещен: требуются права администратора",
		)
	}

	// Get target user information
	targetUser, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Hash new password with bcrypt
	newPasswordHash, err := password.HashPasswordBcrypt(newPassword)
	if err != nil {
		return fmt.Errorf("%s: hash new password with bcrypt: %w", op, err)
	}

	// Update password in database
	err = s.repo.UpdateUserPassword(ctx, targetUser.ID, newPasswordHash)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Invalidate all tokens for this user (force re-login on all devices)
	if s.tokenBlacklist != nil {
		if invalidateErr := s.tokenBlacklist.InvalidateUserTokens(
			ctx,
			int64(targetUser.ID),
			userTokenInvalidationTTL,
		); invalidateErr != nil {
			logger.Error(ctx, "Failed to invalidate user tokens after admin password change",
				slog.String("operation", op),
				logger.WithError(invalidateErr),
				slog.Int64("user_id", int64(targetUser.ID)))
			// Don't fail the password change if token invalidation fails
			// Password is already changed, user can still log in with new password
		}
	}

	return nil
}
