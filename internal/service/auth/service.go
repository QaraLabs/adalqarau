package auth

import (
	"github.com/DACA-Project/daca-api/internal/models"
)

const jwtAliveTime = 60 * 60 * 24 * 7

type Repository interface {
	GetUser(username, passwordHash string) (models.User, error)
	UserExists(username string) (bool, error)
	CreateUser(user models.User) error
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
