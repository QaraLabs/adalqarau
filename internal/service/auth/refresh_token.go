package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
)

func (s *Service) RefreshToken(
	ctx context.Context,
	oldRefreshToken string,
) (models.Token, models.User, error) {
	const op = "Service.RefreshToken"

	valid, user, _, err := s.ValidateToken(ctx, oldRefreshToken)
	if err != nil || !valid {
		return models.Token{}, models.User{}, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Неверный токен обновления",
			human_error.Unauthorized,
		)
	}

	accessToken, err := s.generateJWT(user, time.Second*jwtAliveTime)
	if err != nil {
		return models.Token{}, models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	refreshToken, err := s.generateJWT(user, time.Second*refreshTokenExpiry)
	if err != nil {
		return models.Token{}, models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	token := models.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, user, nil
}
