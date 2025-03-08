package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) RefreshToken(ctx context.Context, oldRefreshToken string) (token models.Token, regions []int32, err error) {
	valid, username, _, regions, err := s.ValidateToken(ctx, oldRefreshToken)
	if err != nil || !valid {
		return token, nil, fmt.Errorf("invalid refresh token")
	}

	accessToken, err := s.generateJWT(username, time.Second*jwtAliveTime, regions)
	if err != nil {
		return token, nil, err
	}

	refreshToken, err := s.generateJWT(username, time.Second*refreshTokenExpiry, regions)
	if err != nil {
		return token, nil, err
	}

	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, regions, nil
}
