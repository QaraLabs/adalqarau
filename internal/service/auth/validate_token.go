package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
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
		// Check if it's a token expiration error
		if strings.Contains(err.Error(), "token is expired") {
			return false, models.User{}, 0, human_error.Unauthorized(
				fmt.Errorf("%s: token has invalid claims: token is expired", op),
				"Токен авторизации истёк",
			)
		}
		if strings.Contains(err.Error(), "token is malformed") ||
			strings.Contains(err.Error(), "signature is invalid") {
			return false, models.User{}, 0, human_error.Unauthorized(
				fmt.Errorf("%s: token has invalid format or signature", op),
				"Неверный формат токена авторизации",
			)
		}
		return false, models.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: %w", op, err),
			"Неверный токен авторизации",
		)
	}

	if !token.Valid {
		return false, models.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: %w", op, errors.New("invalid token")),
			"Неверный токен авторизации",
		)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false, models.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: invalid token claims format", op),
			"Неверный формат токена авторизации",
		)
	}

	username, ok := claims["username"].(string)
	if !ok {
		return false, models.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: invalid token claims", op),
			"Неверные данные в токене авторизации",
		)
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return false, models.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: invalid expiration in token", op),
			"Неверный срок действия токена",
		)
	}

	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		// User not found should be treated as unauthorized (token is for non-existent user)
		return false, models.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: user not found: %w", op, err),
			"Пользователь не найден",
		)
	}

	return true, user, int64(exp), nil
}
