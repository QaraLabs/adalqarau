package auth

import (
	"time"

	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/golang-jwt/jwt/v5"
)

func (s *Service) Login(username, password string) (string, error) {
	passwordHash, err := tools.GetPasswordHash(password, s.secretKey)
	if err != nil {
		return "", err
	}

	user, err := s.repo.GetUser(username, passwordHash)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": user.Username,
		"exp":      jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
	})

	tokenString, err := token.SignedString([]byte(s.secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
