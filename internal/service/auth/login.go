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

func (s *Service) Login(ctx context.Context, user models.User) (models.Token, models.User, error) {
	passwordHash, err := getPasswordHash(user.Password, s.secretKey)
	if err != nil {
		return models.Token{}, models.User{}, err
	}

	user, err = s.repo.GetUser(ctx, user.Username, passwordHash)
	if err != nil {
		return models.Token{}, models.User{}, err
	}

	accessToken, err := s.generateJWT(user, time.Second*jwtAliveTime)
	if err != nil {
		return models.Token{}, models.User{}, err
	}

	refreshToken, err := s.generateJWT(user, time.Second*refreshTokenExpiry)
	if err != nil {
		return models.Token{}, models.User{}, err
	}

	token := models.Token{}
	token.AccessToken = accessToken
	token.RefreshToken = refreshToken
	token.ExpiresIn = jwtAliveTime

	return token, user, nil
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
