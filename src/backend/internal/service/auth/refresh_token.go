package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"

	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
)

func (s *Service) RefreshToken(
	ctx context.Context,
	oldRefreshToken string,
) (auth.Token, auth.User, error) {
	const op = "Service.RefreshToken"

	valid, user, _, err := s.ValidateToken(ctx, oldRefreshToken)
	if err != nil || !valid {
		return auth.Token{}, auth.User{}, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Неверный токен обновления",
			human_error.Unauthorized,
		)
	}

	accessToken, err := s.generateJWT(user, time.Second*jwtAliveTime)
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
	token.ExpiresIn = jwtAliveTime

	return token, user, nil
}
