package auth

import (
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
)

func (s *Service) Register(username, password string) (accessToken, refreshToken string, expiresIn int64, err error) {
	exists, err := s.repo.UserExists(username)
	if err != nil {
		return "", "", 0, err
	}
	if exists {
		return "", "", 0, models.ErrUserAlreadyExists
	}

	passwordHash, err := tools.GetPasswordHash(password, s.secretKey)
	if err != nil {
		return "", "", 0, err
	}

	user := models.User{
		Username: username,
		Password: passwordHash,
		Regions:  []int32{},
	}
	if err = s.repo.CreateUser(user); err != nil {
		return "", "", 0, err
	}

	accessToken, err = s.generateJWT(username, user.Regions, time.Second*jwtAliveTime)
	if err != nil {
		return "", "", 0, err
	}

	refreshToken, err = s.generateJWT(username, user.Regions, time.Second*refreshTokenExpiry)
	if err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, jwtAliveTime, nil
}
