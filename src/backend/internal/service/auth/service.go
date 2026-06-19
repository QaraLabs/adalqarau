package auth

import (
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	token_blacklist "github.com/QaraLabs/adalqarau/src/backend/internal/service/token_blacklist"

	"github.com/golang-jwt/jwt/v5"
)

const (
	accessTokenTTL           = 1 * time.Hour
	refreshTokenTTL          = 365 * 24 * time.Hour
	userTokenInvalidationTTL = refreshTokenTTL
)

type Service struct {
	queries        *db.Queries
	secretKey      string
	tokenBlacklist *token_blacklist.Service
}

func NewAuthService(
	queries *db.Queries,
	secretKey string,
	tokenBlacklist *token_blacklist.Service,
) *Service {
	return &Service{
		queries:        queries,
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

func (s *Service) generateRefreshJWT(user auth.User, expiresIn time.Duration) (string, error) {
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
		"token_type": "refresh",
		"regions":    user.Regions,
		"name":       user.Name,
		"roles":      roleIDs,
	})

	return token.SignedString([]byte(s.secretKey))
}
