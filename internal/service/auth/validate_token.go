package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/DACA-Project/daca-api/internal/model/auth"

	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/golang-jwt/jwt/v5"
)

// ValidateToken checks if the provided JWT token is valid and extracts user information from it.
// valid, user, exp, err := ValidateToken(ctx, tokenString).
func (s *Service) ValidateToken(
	ctx context.Context,
	tokenString string,
) (bool, auth.User, int64, error) {
	const op = "Service.ValidateToken"

	token, err := jwt.Parse(tokenString, func(_ *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		// Check specific JWT validation errors using error types
		var validationErr *jwt.ValidationError
		if errors.As(err, &validationErr) {
			// Check if token is expired
			if validationErr.Errors&jwt.ValidationErrorExpired != 0 {
				return false, auth.User{}, 0, human_error.Unauthorized(
					fmt.Errorf("%s: token has invalid claims: token is expired", op),
					"Токен авторизации истёк",
				)
			}
			// Check if token is malformed or has invalid signature
			if validationErr.Errors&(jwt.ValidationErrorMalformed|jwt.ValidationErrorSignatureInvalid) != 0 {
				return false, auth.User{}, 0, human_error.Unauthorized(
					fmt.Errorf("%s: token has invalid format or signature", op),
					"Неверный формат токена авторизации",
				)
			}
		}
		// Generic validation error
		return false, auth.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: %w", op, err),
			"Неверный токен авторизации",
		)
	}

	if !token.Valid {
		return false, auth.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: %w", op, errors.New("invalid token")),
			"Неверный токен авторизации",
		)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false, auth.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: invalid token claims format", op),
			"Неверный формат токена авторизации",
		)
	}

	username, ok := claims["username"].(string)
	if !ok {
		return false, auth.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: invalid token claims", op),
			"Неверные данные в токене авторизации",
		)
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return false, auth.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: invalid expiration in token", op),
			"Неверный срок действия токена",
		)
	}

	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		// User not found should be treated as unauthorized (token is for non-existent user)
		return false, auth.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: %w", op, err),
			"Пользователь не найден",
		)
	}

	return true, user, int64(exp), nil
}
