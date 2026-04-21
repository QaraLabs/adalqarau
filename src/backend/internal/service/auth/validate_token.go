package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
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

	if tokenType, hasTokenType := claims["token_type"].(string); hasTokenType &&
		tokenType == "refresh" {
		return false, auth.User{}, 0, human_error.Unauthorized(
			fmt.Errorf("%s: refresh token cannot be used as access token", op),
			"Неверный токен авторизации",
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

	// Check token blacklist status
	if checkErr := s.checkTokenBlacklist(ctx, tokenString, claims, user.ID, op); checkErr != nil {
		return false, auth.User{}, 0, checkErr
	}

	return true, user, int64(exp), nil
}

func (s *Service) checkTokenBlacklist(
	ctx context.Context,
	tokenString string,
	claims jwt.MapClaims,
	userID int32,
	operation string,
) error {
	// Skip if blacklist service is not available
	if s.tokenBlacklist == nil {
		return nil
	}

	// Check if token is blacklisted
	isBlacklisted, blacklistErr := s.tokenBlacklist.IsBlacklisted(ctx, tokenString)
	if blacklistErr != nil {
		return human_error.Unauthorized(
			fmt.Errorf("%s: failed to check token blacklist: %w", operation, blacklistErr),
			"Ошибка проверки токена",
		)
	}
	if isBlacklisted {
		return human_error.Unauthorized(
			fmt.Errorf("%s: token is blacklisted", operation),
			"Токен был отозван",
		)
	}

	// Check if user's tokens have been invalidated (e.g., password change)
	iat, hasIat := claims["iat"].(float64)
	if !hasIat {
		return nil
	}

	issuedAt := time.Unix(int64(iat), 0)
	isValid, validErr := s.tokenBlacklist.IsUserTokenValid(ctx, int64(userID), issuedAt)
	if validErr != nil {
		return human_error.Unauthorized(
			fmt.Errorf("%s: failed to check user token validity: %w", operation, validErr),
			"Ошибка проверки токена",
		)
	}

	if !isValid {
		return human_error.Unauthorized(
			fmt.Errorf("%s: user tokens have been invalidated", operation),
			"Токен был отозван",
		)
	}

	return nil
}
