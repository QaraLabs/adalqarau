package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
	"github.com/DACA-Project/daca-api/internal/tools/password"
)

func (s *Service) Login(
	ctx context.Context,
	loginReq auth.User,
	rememberMe bool,
) (auth.Token, auth.User, error) {
	const op = "Service.Login"

	// Получаем пользователя по username (без фильтрации по паролю)
	user, err := s.repo.GetUserByUsername(ctx, loginReq.Username)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: user not found: %w", op, err)
	}

	// Проверяем пароль используя hybrid подход
	isLegacy, err := password.VerifyPasswordHybrid(loginReq.Password, user.Password, s.secretKey)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: invalid credentials: %w", op, err)
	}

	// Если это legacy пароль, обновляем его до bcrypt в фоне
	if isLegacy {
		logger.Info(ctx, "Detected legacy password, upgrading to bcrypt",
			logger.WithString("username", user.Username),
			logger.WithInt64("user_id", int64(user.ID)))

		go s.upgradeUserPasswordToBcrypt(context.Background(), user.ID, loginReq.Password)
	}

	// Use longer token expiry if remember me is enabled.
	tokenExpiry := jwtAliveTime
	if rememberMe {
		tokenExpiry = jwtAliveTimeRememberMe
	}

	accessToken, err := s.generateJWT(user, time.Second*time.Duration(tokenExpiry))
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	refreshToken, err := s.generateJWT(user, time.Second*refreshTokenExpiry)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	token := auth.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = int64(tokenExpiry)

	// Do not return password hash to callers
	user.Password = ""

	return token, user, nil
}

// upgradeUserPasswordToBcrypt обновляет пароль пользователя с legacy HMAC на bcrypt
// LEGACY CODE - TODO: Remove after 2025-09-15
// This function will be removed after all users migrate to bcrypt.
func (s *Service) upgradeUserPasswordToBcrypt(
	ctx context.Context,
	userID int32,
	plainPassword string,
) {
	logger.Debug(
		ctx,
		"Starting password upgrade to bcrypt",
		logger.WithInt64("user_id", int64(userID)),
	)

	// Хешируем новый пароль с bcrypt
	newHash, err := password.HashPasswordBcrypt(plainPassword)
	if err != nil {
		logger.Error(ctx, "Failed to hash password with bcrypt during upgrade",
			logger.WithInt64("user_id", int64(userID)),
			logger.WithError(err))
		return
	}

	// Обновляем пароль в базе данных
	err = s.repo.UpdateUserPassword(ctx, userID, newHash)
	if err != nil {
		logger.Error(ctx, "Failed to update password in database",
			logger.WithInt64("user_id", int64(userID)),
			logger.WithError(err))
		return
	}

	logger.Info(
		ctx,
		"Password successfully upgraded to bcrypt",
		logger.WithInt64("user_id", int64(userID)),
	)
}
