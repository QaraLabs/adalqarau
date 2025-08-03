package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/tools/password"
)

func (s *Service) Login(ctx context.Context, user auth.User) (auth.Token, auth.User, error) {
	const op = "Service.Login"

	passwordHash, err := password.HashPassword(user.Password, s.secretKey)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	user, err = s.repo.GetUser(ctx, user.Username, passwordHash)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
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
