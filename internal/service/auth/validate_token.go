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
	_ context.Context,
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

	regionsClaim, ok := claims["regions"].([]interface{})
	if !ok {
		log.Warn().Msg("No regions in token")
		return true, models.User{Username: username}, int64(exp), nil
	}

	name, ok := claims["name"].(string)
	if !ok {
		log.Warn().Msg("No name in token")
		return true, models.User{Username: username}, int64(exp), nil
	}

	var regions []int32
	var region float64
	for _, r := range regionsClaim {
		if region, ok = r.(float64); ok {
			regions = append(regions, int32(region))
		} else {
			log.Warn().Msgf("Invalid region type: %v", r)
		}
	}

	return true, models.User{Regions: regions, Name: name, Username: username}, int64(exp), nil
}
