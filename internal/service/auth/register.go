package auth

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
)

func (s *Service) Register(ctx context.Context, username, password string, regions []int32) (token models.Token, err error) {
	exists, err := s.repo.UserExists(ctx, username)
	if err != nil {
		return models.Token{}, err
	}
	if exists {
		return models.Token{}, models.ErrUserAlreadyExists
	}

	passwordHash, err := tools.GetPasswordHash(password, s.secretKey)
	if err != nil {
		return models.Token{}, err
	}

	user := models.User{
		Username: username,
		Password: passwordHash,
		Regions:  regions,
	}
	if err = s.repo.CreateUser(ctx, user); err != nil {
		return models.Token{}, err
	}

	accessToken, err := s.generateJWT(username, time.Second*jwtAliveTime, regions)
	if err != nil {
		return models.Token{}, err
	}

	refreshToken, err := s.generateJWT(username, time.Second*refreshTokenExpiry, regions)
	if err != nil {
		return models.Token{}, err
	}

	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, nil
}
