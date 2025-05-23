package auth

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) Register(ctx context.Context, user models.User) (models.Token, error) {
	if user.Username == "" || user.Password == "" {
		return models.Token{}, status.Errorf(
			codes.InvalidArgument,
			"Username and password are required",
		)
	}

	if len(user.Regions) == 0 {
		return models.Token{}, status.Errorf(
			codes.InvalidArgument,
			"At least one region is required",
		)
	}
	if user.Name == "" {
		return models.Token{}, status.Errorf(codes.InvalidArgument, "Name is required")
	}
	exists, err := s.repo.UserExists(ctx, user.Username)
	if err != nil {
		return models.Token{}, err
	}
	if exists {
		return models.Token{}, models.ErrUserAlreadyExists
	}

	passwordHash, err := getPasswordHash(user.Password, s.secretKey)
	if err != nil {
		return models.Token{}, err
	}

	user.Password = passwordHash

	if err = s.repo.CreateUser(ctx, user); err != nil {
		return models.Token{}, err
	}

	accessToken, err := s.generateJWT(user, time.Second*jwtAliveTime)
	if err != nil {
		return models.Token{}, err
	}

	refreshToken, err := s.generateJWT(user, time.Second*refreshTokenExpiry)
	if err != nil {
		return models.Token{}, err
	}

	token := models.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, nil
}
