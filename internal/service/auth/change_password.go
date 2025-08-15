package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/DACA-Project/daca-api/internal/tools/context/context_info"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/DACA-Project/daca-api/internal/tools/password"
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
		op                = "Service.ChangePassword"
		minPasswordLength = 8
	)

	// Validate new password length
	if len(strings.TrimSpace(newPassword)) < minPasswordLength {
		return human_error.BadRequest(nil, "Новый пароль должен содержать минимум 8 символов")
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

		// Verify current password using hybrid method
		_, err = password.VerifyPasswordHybrid(currentPassword, targetUser.Password, s.secretKey)
		if err != nil {
			return human_error.BadRequest(err, "Неверный текущий пароль")
		}
	}

	// Новые пароли всегда хешируются с bcrypt
	newPasswordHash, err := password.HashPasswordBcrypt(newPassword)
	if err != nil {
		return fmt.Errorf("%s: failed to hash new password with bcrypt: %w", op, err)
	}

	// Update password in database
	err = s.repo.UpdateUserPassword(ctx, targetUser.ID, newPasswordHash)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
