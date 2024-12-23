package auth

import (
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

func (s *Service) ValidateToken(tokenString string) (bool, string, int64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return false, "", 0, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		username, ok := claims["username"].(string)
		if !ok {
			return false, "", 0, fmt.Errorf("invalid token claims")
		}

		exp, ok := claims["exp"].(float64)
		if !ok {
			return false, "", 0, fmt.Errorf("invalid expiration in token")
		}

		return true, username, int64(exp), nil
	}

	return false, "", 0, fmt.Errorf("invalid token")
}
