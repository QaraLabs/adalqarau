package password

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// HashPassword generates a password hash using HMAC-SHA256 with the provided secret key.
func HashPassword(password, secretKey string) (string, error) {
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
