package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/models"
	jwt "github.com/golang-jwt/jwt/v5"
)

// ValidateToken checks if the provided JWT token is valid and extracts user information from it.
// valid, user, exp, err := ValidateToken(ctx, tokenString).
func (s *Service) ValidateToken(
	ctx context.Context,
	tokenString string,
) (bool, models.User, int64, error) {
	const op = "Service.ValidateToken"

	token, err := jwt.Parse(tokenString, func(_ *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return false, models.User{}, 0, fmt.Errorf("%s: %w", op, err)
	}

	if !token.Valid {
		return false, models.User{}, 0, fmt.Errorf("%s: %w", op, errors.New("invalid token"))
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false, models.User{}, 0, fmt.Errorf(
			"%s: %w",
			op,
			errors.New("invalid token claims format"),
		)
	}

	username, ok := claims["username"].(string)
	if !ok {
		return false, models.User{}, 0, fmt.Errorf("%s: %w", op, errors.New("invalid token claims"))
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return false, models.User{}, 0, fmt.Errorf(
			"%s: %w",
			op,
			errors.New("invalid expiration in token"),
		)
	}

	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return false, models.User{}, 0, fmt.Errorf("%s: %w", op, err)
	}

	return true, user, int64(exp), nil
}
