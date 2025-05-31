package auth

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
	jwt "github.com/golang-jwt/jwt/v5"
)

const (
	jwtAliveTime       = 60 * 60 * 24 * 7  // 7 days
	refreshTokenExpiry = 60 * 60 * 24 * 30 // 30 days
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	GetUser(ctx context.Context, username, passwordHash string) (models.User, error)
	GetUserByUsername(ctx context.Context, username string) (models.User, error)
	UserExists(ctx context.Context, username string) (bool, error)
	CreateUser(ctx context.Context, user models.User) error
	SetUserRoles(ctx context.Context, userID int32, roles models.UserRoles) error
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

func (s *Service) generateJWT(user models.User, expiresIn time.Duration) (string, error) {
	// Convert roles to int32 array for JWT
	roleIDs := make([]int32, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = int32(role)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": user.Username,
		"exp":      jwt.NewNumericDate(time.Now().Add(expiresIn)),
		"regions":  user.Regions,
		"name":     user.Name,
		"roles":    roleIDs,
	})
	return token.SignedString([]byte(s.secretKey))
}
