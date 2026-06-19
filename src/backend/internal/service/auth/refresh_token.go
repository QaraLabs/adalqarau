package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"

	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/golang-jwt/jwt/v5"
)

func (s *Service) RefreshToken(
	ctx context.Context,
	oldRefreshToken string,
) (auth.Token, auth.User, error) {
	const op = "auth.Service.RefreshToken"

	user, _, err := s.validateRefreshToken(ctx, oldRefreshToken)
	if err != nil {
		return auth.Token{}, auth.User{}, human_error.GetHumanErrorOrWrap(
			op,
			err,
			human_error.MsgInvalidRefreshToken,
			human_error.Unauthorized,
		)
	}

	accessToken, err := s.generateJWT(user, accessTokenTTL)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	refreshToken, err := s.generateRefreshJWT(user, refreshTokenTTL)
	if err != nil {
		return auth.Token{}, auth.User{}, fmt.Errorf("%s: %w", op, err)
	}

	if s.tokenBlacklist != nil {
		rotateErr := s.tokenBlacklist.RotateRefreshToken(
			ctx,
			int64(user.ID),
			oldRefreshToken,
			refreshToken,
			false,
			time.Now().Add(refreshTokenTTL),
		)
		if rotateErr != nil {
			return auth.Token{}, auth.User{}, human_error.Unauthorized(
				fmt.Errorf("%s: invalid refresh session: %w", op, rotateErr),
				human_error.MsgInvalidRefreshToken,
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
	const op = "auth.Service.validateRefreshToken"

	token, err := jwt.Parse(tokenString, func(_ *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})
	if err != nil {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: %w", op, err),
			human_error.MsgInvalidRefreshToken,
		)
	}

	if !token.Valid {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: invalid token", op),
			human_error.MsgInvalidRefreshToken,
		)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: invalid token claims", op),
			human_error.MsgInvalidRefreshToken,
		)
	}

	tokenType, ok := claims["token_type"].(string)
	if ok && tokenType != "refresh" {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: token is not refresh token", op),
			human_error.MsgInvalidRefreshToken,
		)
	}

	username, ok := claims["username"].(string)
	if !ok || username == "" {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: missing username in claims", op),
			human_error.MsgInvalidRefreshToken,
		)
	}

	user, err := s.getUserByUsername(ctx, username)
	if err != nil {
		return auth.User{}, nil, human_error.Unauthorized(
			fmt.Errorf("%s: user not found: %w", op, err),
			human_error.MsgInvalidRefreshToken,
		)
	}

	if checkErr := s.checkTokenBlacklist(ctx, tokenString, claims, user.ID, op); checkErr != nil {
		return auth.User{}, nil, checkErr
	}

	return user, claims, nil
}
