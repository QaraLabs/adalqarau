package auth

import (
	"context"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	log "github.com/sirupsen/logrus"
)

func (s *Service) ValidateToken(ctx context.Context, tokenString string) (bool, string, int64, []int32, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return false, "", 0, nil, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		username, ok := claims["username"].(string)
		if !ok {
			return false, "", 0, nil, fmt.Errorf("invalid token claims")
		}

		exp, ok := claims["exp"].(float64)
		if !ok {
			return false, "", 0, nil, fmt.Errorf("invalid expiration in token")
		}

		regionsClaim, ok := claims["regions"].([]interface{})
		if !ok {
			log.Warn("No regions in token")
			return true, username, int64(exp), nil, nil
		}

		var regions []int32
		for _, r := range regionsClaim {
			if region, ok := r.(float64); ok {
				regions = append(regions, int32(region))
			} else {
				log.Warnf("Invalid region type: %v", r)
			}
		}

		return true, username, int64(exp), regions, nil
	}

	return false, "", 0, nil, fmt.Errorf("invalid token")
}
