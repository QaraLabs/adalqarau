package auth

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
)

func (s *Service) Login(ctx context.Context, username, password string) (token models.Token, regions []int32, err error) {
	passwordHash, err := tools.GetPasswordHash(password, s.secretKey)
	if err != nil {
		return token, nil, err
	}

	user, regions, err := s.repo.GetUser(ctx, username, passwordHash)
	if err != nil {
		return token, nil, err
	}

	accessToken, err := s.generateJWT(user.Username, time.Second*jwtAliveTime, regions)
	if err != nil {
		return token, nil, err
	}

	refreshToken, err := s.generateJWT(user.Username, time.Second*refreshTokenExpiry, regions)
	if err != nil {
		return token, nil, err
	}

	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, regions, nil
}
