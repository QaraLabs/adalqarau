package auth

import (
	"context"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/golang-jwt/jwt/v5"

	"github.com/rs/zerolog/log"
)

func (s *Service) ValidateToken(ctx context.Context, tokenString string) (bool, models.User, int64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return false, models.User{}, 0, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		username, ok := claims["username"].(string)
		if !ok {
			return false, models.User{}, 0, fmt.Errorf("invalid token claims")
		}

		exp, ok := claims["exp"].(float64)
		if !ok {
			return false, models.User{}, 0, fmt.Errorf("invalid expiration in token")
		}

		regionsClaim, ok := claims["regions"].([]interface{})
		if !ok {
			log.Warn().Msg("No regions in token")
			return true, models.User{}, int64(exp), nil
		}

		name, ok := claims["name"].(string)
		if !ok {
			log.Warn().Msg("No name in token")
			return true, models.User{}, int64(exp), nil
		}

		var regions []int32
		for _, r := range regionsClaim {
			if region, ok := r.(float64); ok {
				regions = append(regions, int32(region))
			} else {
				log.Warn().Msgf("Invalid region type: %v", r)
			}
		}

		return true, models.User{Regions: regions, Name: name, Username: username}, int64(exp), nil
	}

	return false, models.User{}, 0, fmt.Errorf("invalid token")
}
