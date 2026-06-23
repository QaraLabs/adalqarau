package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/password"
)

func (s *Service) Login(
	ctx context.Context,
	loginReq auth.User,
) (auth.Token, auth.User, error) {
	const op = "auth.Service.Login"

	// Получаем пользователя по username (без фильтрации по паролю)
	user, err := s.getUserByUsername(ctx, loginReq.Username)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: user not found: %w", op, err)
	}

	// Проверяем пароль используя bcrypt
	err = password.VerifyPasswordBcrypt(loginReq.Password, user.Password)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: invalid credentials: %w", op, err)
	}

	token, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	user.Password = ""

	return token, user, nil
}

func (s *Service) issueTokenPair(ctx context.Context, user auth.User) (auth.Token, error) {
	const op = "auth.Service.issueTokenPair"

	accessToken, err := s.generateJWT(user, accessTokenTTL)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}

	refreshToken, err := s.generateRefreshJWT(user, refreshTokenTTL)
	if err != nil {
		return auth.Token{}, fmt.Errorf("%s: %w", op, err)
	}

	if s.tokenBlacklist != nil {
		if err = s.tokenBlacklist.StoreRefreshToken(
			ctx,
			int64(user.ID),
			refreshToken,
			false,
			time.Now().Add(refreshTokenTTL),
		); err != nil {
			return auth.Token{}, fmt.Errorf(
				"%s: persist refresh token: %w",
				op,
				err,
			)
		}
	}

	token := auth.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = int64(accessTokenTTL.Seconds())

	return token, nil
}
