package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) Login(ctx context.Context, username, password string) (token models.Token, regions []int32, err error) {
	passwordHash, err := getPasswordHash(password, s.secretKey)
	if err != nil {
		return token, nil, err
	}

	user, regions, err := s.repo.GetUser(ctx, username, passwordHash)
	if err != nil {
		return token, nil, err
	}

	accessToken, err := s.generateJWT(user.Username, time.Second*jwtAliveTime, regions)
	if err != nil {
		return token, nil, err
	}

	refreshToken, err := s.generateJWT(user.Username, time.Second*refreshTokenExpiry, regions)
	if err != nil {
		return token, nil, err
	}

	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, regions, nil
}

func getPasswordHash(password, secretKey string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	if secretKey == "" {
		return "", errors.New("secret key cannot be empty")
	}

	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(password))
	hash := h.Sum(nil)

	return hex.EncodeToString(hash), nil
}
