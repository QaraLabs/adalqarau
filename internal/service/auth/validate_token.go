package auth

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	log "github.com/sirupsen/logrus"
)

func (s *Service) ValidateToken(tokenString string) (bool, string, []int32, int64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	var regions []int32
	if err != nil {
		return false, "", regions, 0, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		username, ok := claims["username"].(string)
		if !ok {
			return false, "", regions, 0, fmt.Errorf("invalid token claims")
		}

		regions, ok = claims["regions"].([]int32)
		if !ok {
			log.Error("No regions in token of user: ", username)
		}

		exp, ok := claims["exp"].(float64)
		if !ok {
			return false, "", regions, 0, fmt.Errorf("invalid expiration in token")
		}

		return true, username, regions, int64(exp), nil
	}

	return false, "", regions, 0, fmt.Errorf("invalid token")
}
