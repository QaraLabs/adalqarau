package auth

import (
	"context"
	"errors"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) RefreshToken(
	ctx context.Context,
	oldRefreshToken string,
) (models.Token, models.User, error) {
	valid, user, _, err := s.ValidateToken(ctx, oldRefreshToken)
	if err != nil || !valid {
		return models.Token{}, models.User{}, errors.New("invalid refresh token")
	}

	accessToken, err := s.generateJWT(user, time.Second*jwtAliveTime)
	if err != nil {
		return models.Token{}, models.User{}, err
	}

	refreshToken, err := s.generateJWT(user, time.Second*refreshTokenExpiry)
	if err != nil {
		return models.Token{}, models.User{}, err
	}

	token := models.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, user, nil
}
