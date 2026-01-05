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

	// Проверяем пароль используя bcrypt
	err = password.VerifyPasswordBcrypt(loginReq.Password, user.Password)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: invalid credentials: %w", op, err)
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
