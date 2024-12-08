package auth

import (
	"fmt"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools"
	"github.com/golang-jwt/jwt/v5"
)

type Repository interface {
	GetUser(username, passwordHash string) (models.User, error)
}

type Service struct {
	repo      Repository
	secretKey string
}

func NewAuthService(repo Repository, secretKey string) *Service {
	return &Service{
		repo:      repo,
		secretKey: secretKey,
	}
}

func (s *Service) Login(username, password string) (string, error) {
	passwordHash, err := tools.GetPasswordHash(password)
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

func (s *Service) ValidateToken(tokenString string) (bool, string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return false, "", err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		username, ok := claims["username"].(string)
		if !ok {
			return false, "", fmt.Errorf("invalid token claims")
		}
		return true, username, nil
	}

	return false, "", fmt.Errorf("invalid token")
}
