package auth

import (
	"time"

	"github.com/DACA-Project/daca-api/internal/tools"
)

func (s *Service) Login(username, password string) (accessToken, refreshToken string, expiresIn int64, err error) {
	passwordHash, err := tools.GetPasswordHash(password, s.secretKey)
	if err != nil {
		return "", "", 0, err
	}

	user, err := s.repo.GetUser(username, passwordHash)
	if err != nil {
		return "", "", 0, err
	}

	accessToken, err = s.generateJWT(user.Username, user.Regions, time.Second*jwtAliveTime)
	if err != nil {
		return "", "", 0, err
	}

	refreshToken, err = s.generateJWT(user.Username, user.Regions, time.Second*refreshTokenExpiry)
	if err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, jwtAliveTime, nil
}
