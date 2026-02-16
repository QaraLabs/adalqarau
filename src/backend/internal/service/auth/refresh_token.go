package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/DACA-Project/daca/src/backend/internal/model/auth"

	"github.com/DACA-Project/daca/src/backend/internal/tools/human_error"
	"github.com/golang-jwt/jwt/v5"
)

func (s *Service) RefreshToken(
	ctx context.Context,
	oldRefreshToken string,
) (auth.Token, auth.User, error) {
	const op = "Service.RefreshToken"

	user, claims, err := s.validateRefreshToken(ctx, oldRefreshToken)
	if err != nil {
		return auth.Token{}, auth.User{}, human_error.GetHumanErrorOrWrap(
			op,
			err,
			"Неверный токен обновления",
			human_error.Unauthorized,
		)
	}

	rememberMe := false
	if extractedRememberMe, ok := claims["remember_me"].(bool); ok {
		rememberMe = extractedRememberMe
	}

	refreshExpiry := refreshTokenTTL
	if rememberMe {
		refreshExpiry = rememberRefreshTokenTTL
	}

	accessToken, err := s.generateJWT(user, accessTokenTTL)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	refreshToken, err := s.generateRefreshJWT(user, refreshExpiry, rememberMe)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	if s.tokenBlacklist != nil {
		rotateErr := s.tokenBlacklist.RotateRefreshToken(
			ctx,
			int64(user.ID),
			oldRefreshToken,
			refreshToken,
			rememberMe,
			time.Now().Add(refreshExpiry),
		)
		if rotateErr != nil {
			return auth.Token{}, auth.User{}, human_error.Unauthorized(
				fmt.Errorf("%s: invalid refresh session: %w", op, rotateErr),
				"Неверный токен обновления",
			)
		}
	}

	token := auth.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = int64(accessTokenTTL.Seconds())

	return token, user, nil
}

func (s *Service) validateRefreshToken(
	ctx context.Context,
	tokenString string,
) (auth.User, jwt.MapClaims, error) {
	const op = "Service.validateRefreshToken"

	token, err := jwt.Parse(tokenString, func(_ *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: %w", op, err),
			"Неверный токен обновления",
		)
	}

	if !token.Valid {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: invalid token", op),
			"Неверный токен обновления",
		)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: invalid token claims", op),
			"Неверный токен обновления",
		)
	}

	tokenType, ok := claims["token_type"].(string)
	if ok && tokenType != "refresh" {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: token is not refresh token", op),
			"Неверный токен обновления",
		)
	}

	username, ok := claims["username"].(string)
	if !ok || username == "" {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: missing username in claims", op),
			"Неверный токен обновления",
		)
	}

	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: user not found: %w", op, err),
			"Неверный токен обновления",
		)
	}

	if checkErr := s.checkTokenBlacklist(ctx, tokenString, claims, user.ID, op); checkErr != nil {
		return auth.User{}, nil, checkErr
	}

	return user, claims, nil
}
