package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/tools/password"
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

	// Проверяем пароль используя bcrypt
	err = password.VerifyPasswordBcrypt(loginReq.Password, user.Password)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: invalid credentials: %w", op, err)
	}

	// Use longer token expiry if remember me is enabled.
	refreshExpiry := refreshTokenTTL
	if rememberMe {
		refreshExpiry = rememberRefreshTokenTTL
	}

	accessToken, err := s.generateJWT(user, accessTokenTTL)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	refreshToken, err := s.generateRefreshJWT(user, refreshExpiry, rememberMe)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	if s.tokenBlacklist != nil {
		if err = s.tokenBlacklist.StoreRefreshToken(
			ctx,
			int64(user.ID),
			refreshToken,
			rememberMe,
			time.Now().Add(refreshExpiry),
		); err != nil {
			return auth.Token{}, auth.User{}, fmt.Errorf(
				"%s: failed to persist refresh token: %w",
				op,
				err,
			)
		}
	}

	token := auth.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = int64(accessTokenTTL.Seconds())

	// Do not return password hash to callers
	user.Password = ""

	return token, user, nil
}
