package auth

import (
	"context"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/region"
	"github.com/DACA-Project/daca/src/backend/internal/service/token_blacklist"

	"github.com/golang-jwt/jwt/v5"
)

const (
	accessTokenTTL           = 5 * time.Minute
	refreshTokenTTL          = 8 * time.Hour
	rememberRefreshTokenTTL  = 7 * 24 * time.Hour
	userTokenInvalidationTTL = rememberRefreshTokenTTL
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
	repo           Repository
	secretKey      string
	tokenBlacklist *token_blacklist.Service
}

func NewAuthService(
	repo Repository,
	secretKey string,
	tokenBlacklist *token_blacklist.Service,
) *Service {
	return &Service{
		repo:           repo,
		secretKey:      secretKey,
		tokenBlacklist: tokenBlacklist,
	}
}

func (s *Service) generateJWT(user auth.User, expiresIn time.Duration) (string, error) {
	// Convert roles to int32 array for JWT
	roleIDs := make([]int32, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = int32(role)
	}

	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username":   user.Username,
		"user_id":    user.ID,
		"iat":        jwt.NewNumericDate(now),
		"exp":        jwt.NewNumericDate(now.Add(expiresIn)),
		"token_type": "access",
		"regions":    user.Regions,
		"name":       user.Name,
		"roles":      roleIDs,
	})
	return token.SignedString([]byte(s.secretKey))
}

func (s *Service) generateRefreshJWT(
	user auth.User,
	expiresIn time.Duration,
	rememberMe bool,
) (string, error) {
	roleIDs := make([]int32, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = int32(role)
	}

	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username":    user.Username,
		"user_id":     user.ID,
		"iat":         jwt.NewNumericDate(now),
		"exp":         jwt.NewNumericDate(now.Add(expiresIn)),
		"token_type":  "refresh",
		"remember_me": rememberMe,
		"regions":     user.Regions,
		"name":        user.Name,
		"roles":       roleIDs,
	})

	return token.SignedString([]byte(s.secretKey))
}
