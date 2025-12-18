package auth

import (
	"context"
	"time"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/region"

	"github.com/golang-jwt/jwt/v5"
)

const (
	jwtAliveTime            = 60 * 60          // 1 hour
	jwtAliveTimeRememberMe  = 60 * 60 * 24 * 7 // 1 week (remember me)
	refreshTokenExpiry      = 60 * 60 * 24 * 7 // 1 week
)

//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
	GetUser(ctx context.Context, username, passwordHash string) (auth.User, error)
	GetUserByUsername(ctx context.Context, username string) (auth.User, error)
	GetAllUsers(ctx context.Context) ([]auth.User, error)
	SearchUsers(ctx context.Context, search string, role auth.UserRole) ([]auth.User, error)
	UserExists(ctx context.Context, username string) (bool, error)
	CreateUser(ctx context.Context, user auth.User) error
	SetUserRoles(ctx context.Context, userID int32, roles auth.UserRoles) error
	UpdateUserRegions(ctx context.Context, userID int32, regions region.Regions) error
	UpdateUserPassword(ctx context.Context, userID int32, passwordHash string) error
	UpdateUserName(ctx context.Context, userID int32, name string) error
	DeleteUser(ctx context.Context, userID int32) error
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

func (s *Service) generateJWT(user auth.User, expiresIn time.Duration) (string, error) {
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
