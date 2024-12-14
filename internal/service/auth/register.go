package auth

import (
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/golang-jwt/jwt/v5"
)

func (s *Service) Register(username, password string) (string, error) {
	exists, err := s.repo.UserExists(username)
	if err != nil {
		return "", err
	}
	if exists {
		return "", models.ErrUserAlreadyExists
	}

	passwordHash, err := tools.GetPasswordHash(password, s.secretKey)
	if err != nil {
		return "", err
	}

	user := models.User{
		Username: username,
		Password: passwordHash,
	}
	err = s.repo.CreateUser(user)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	})

	tokenString, err := token.SignedString([]byte(s.secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
