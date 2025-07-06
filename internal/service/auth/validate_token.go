package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	jwt "github.com/golang-jwt/jwt/v5"

	"github.com/rs/zerolog/log"
)

// ValidateToken checks if the provided JWT token is valid and extracts user information from it.
// valid, user, exp, err := ValidateToken(ctx, tokenString).
func (s *Service) ValidateToken(
	ctx context.Context,
	tokenString string,
) (bool, models.User, int64, error) {
	token, err := jwt.Parse(tokenString, func(_ *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return false, models.User{}, 0, fmt.Errorf("invalid token: %w", err)
	}

	if !token.Valid {
		return false, models.User{}, 0, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false, models.User{}, 0, errors.New("invalid token claims format")
	}

	username, ok := claims["username"].(string)
	if !ok {
		return false, models.User{}, 0, errors.New("invalid token claims")
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return false, models.User{}, 0, errors.New("invalid expiration in token")
	}

	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, models.ErrUserNotFound) {
			log.Warn().Msgf("User %s not found in database, but token is valid", username)
			return true, models.User{Username: username}, int64(exp), nil
		}
		log.Error().Err(err).Msgf("Error fetching user %s from database", username)
		return false, models.User{}, 0, fmt.Errorf("error fetching user %s: %w", username, err)
	}

	return true, user, int64(exp), nil
}
