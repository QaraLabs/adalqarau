package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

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
		// Check if it's a token expiration error
		if strings.Contains(err.Error(), "token is expired") {
			return false, auth.User{}, 0, human_error.Unauthorized(
				fmt.Errorf("%s: token has invalid claims: token is expired", op),
				"Токен авторизации истёк",
			)
		}
		if strings.Contains(err.Error(), "token is malformed") ||
			strings.Contains(err.Error(), "signature is invalid") {
			return false, auth.User{}, 0, human_error.Unauthorized(
				fmt.Errorf("%s: token has invalid format or signature", op),
				"Неверный формат токена авторизации",
			)
		}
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

	// Check if token is blacklisted (skip if blacklist service is not available)
	if s.tokenBlacklist != nil {
		isBlacklisted, err := s.tokenBlacklist.IsBlacklisted(ctx, tokenString)
		if err != nil {
			return false, auth.User{}, 0, human_error.Unauthorized(
				fmt.Errorf("%s: failed to check token blacklist: %w", op, err),
				"Ошибка проверки токена",
			)
		}
		if isBlacklisted {
			return false, auth.User{}, 0, human_error.Unauthorized(
				fmt.Errorf("%s: token is blacklisted", op),
				"Токен был отозван",
			)
		}

		// Check if user's tokens have been invalidated (e.g., password change)
		iat, ok := claims["iat"].(float64)
		if ok {
			issuedAt := time.Unix(int64(iat), 0)
			isValid, validErr := s.tokenBlacklist.IsUserTokenValid(ctx, int64(user.ID), issuedAt)
			if validErr != nil {
				return false, auth.User{}, 0, human_error.Unauthorized(
					fmt.Errorf("%s: failed to check user token validity: %w", op, validErr),
					"Ошибка проверки токена",
				)
			}
			if !isValid {
				return false, auth.User{}, 0, human_error.Unauthorized(
					fmt.Errorf("%s: user tokens have been invalidated", op),
					"Токен был отозван",
				)
			}
		}
	}

	return true, user, int64(exp), nil
}
