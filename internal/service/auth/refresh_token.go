package auth

import (
	"fmt"
	"time"
)

func (s *Service) RefreshToken(oldRefreshToken string) (accessToken, refreshToken string, expiresIn int64, err error) {
	valid, username, _, err := s.ValidateToken(oldRefreshToken)
	if err != nil || !valid {
		return "", "", 0, fmt.Errorf("invalid refresh token")
	}

	accessToken, err = s.generateJWT(username, time.Second*jwtAliveTime)
	if err != nil {
		return "", "", 0, err
	}

	refreshToken, err = s.generateJWT(username, time.Second*refreshTokenExpiry)
	if err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, jwtAliveTime, nil
}
