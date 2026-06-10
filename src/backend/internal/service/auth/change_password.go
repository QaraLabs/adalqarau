package auth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/password"
)

// ChangePassword changes the password for a user.
// Users can change their own password (requires current password).
// Administrators can change any user's password (current password not required).
func (s *Service) ChangePassword(
	ctx context.Context,
	username string,
	currentPassword string,
	newPassword string,
) error {
	const (
		op                = "auth.Service.ChangePassword"
		minPasswordLength = 12
	)

	// Validate new password length
	if len(strings.TrimSpace(newPassword)) < minPasswordLength {
		return human_error.BadRequest(nil, "Новый пароль должен содержать минимум 12 символов")
	}

	// Get context information to identify the current user
	contextInfo, err := context_info.GetContextInfo(ctx)
	if err != nil {
		return human_error.AccessDenied(
			err,
			"Доступ запрещен: требуется аутентификация",
		)
	}

	// Determine target user and validate authorization
	targetUsername := username
	if targetUsername == "" {
		// If no username specified, change own password
		targetUsername = contextInfo.Username
	}

	// Check authorization
	isOwnPassword := contextInfo.Username == targetUsername
	isAdmin := contextInfo.Roles.IsAdmin()

	if !isOwnPassword && !isAdmin {
		return human_error.AccessDenied(
			nil,
			"Доступ запрещен: можно изменить только собственный пароль или требуется администраторские права",
		)
	}

	// Get target user information
	targetUser, err := s.repo.GetUserByUsername(ctx, targetUsername)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Verify current password for own password changes (skip for admin changing other's password)
	if isOwnPassword {
		if currentPassword == "" {
			return human_error.BadRequest(
				nil,
				"Текущий пароль обязателен для смены собственного пароля",
			)
		}

		// Verify current password using bcrypt
		err = password.VerifyPasswordBcrypt(currentPassword, targetUser.Password)
		if err != nil {
			return human_error.BadRequest(err, "Неверный текущий пароль")
		}
	}

	// Новые пароли всегда хешируются с bcrypt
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
			logger.Error(ctx, "Failed to invalidate user tokens after password change",
				slog.String("operation", op),
				logger.WithError(invalidateErr),
				slog.Int64("user_id", int64(targetUser.ID)))
			// Don't fail the password change if token invalidation fails
			// Password is already changed, user can still log in with new password
		}
	}

	return nil
}
