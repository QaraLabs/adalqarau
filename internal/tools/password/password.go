package password

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const (
	// BcryptCost - рекомендуемая стоимость для bcrypt.
	BcryptCost = 12
	// LegacyPasswordLength - длина legacy HMAC пароля (64 hex символа).
	LegacyPasswordLength = 64
	PasswordMaxLength    = 72
)

// HashPasswordBcrypt generates a secure password hash using bcrypt.
// This is the recommended method for new password hashing.
func HashPasswordBcrypt(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}
	// bcrypt has a 72-byte input limit; beyond that the extra bytes are ignored.
	// We enforce this to prevent surprising behavior.
	if len([]byte(password)) > PasswordMaxLength {
		return "", errors.New("password length exceeds 72 bytes")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password with bcrypt: %w", err)
	}

	return string(hash), nil
}

// VerifyPasswordBcrypt verifies a password against a bcrypt hash.
func VerifyPasswordBcrypt(password, hash string) error {
	if password == "" {
		return errors.New("password cannot be empty")
	}
	if !strings.HasPrefix(hash, "$2") {
		return errors.New("invalid bcrypt hash")
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// IsLegacyPassword определяет, является ли хеш legacy HMAC паролем.
// Legacy пароли всегда 64 символа (hex encoding SHA256).
func IsLegacyPassword(hash string) bool {
	return len(hash) == LegacyPasswordLength
}

// LEGACY CODE - TODO: Remove after 2025-09-15
// It exists only for migration purposes to support existing users.

// HashPasswordLegacy generates a password hash using HMAC-SHA256 with the provided secret key.
// Deprecated: This function is only for backward compatibility during migration.
// Use HashPasswordBcrypt for new passwords.
func HashPasswordLegacy(password, secretKey string) (string, error) {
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

// VerifyPasswordLegacy verifies a password against a legacy HMAC hash.
// Deprecated: This function is only for backward compatibility during migration.
func VerifyPasswordLegacy(password, hash, secretKey string) error {
	expectedHash, err := HashPasswordLegacy(password, secretKey)
	if err != nil {
		return fmt.Errorf("failed to hash password for verification: %w", err)
	}

	if expectedHash != hash {
		return errors.New("password verification failed")
	}

	return nil
}

// VerifyPasswordHybrid пытается проверить пароль используя оба метода:
// сначала bcrypt (новый), затем legacy HMAC (старый).
// Возвращает информацию о том, какой метод сработал для последующей миграции.
func VerifyPasswordHybrid(password, hash, legacySecretKey string) (bool, error) {
	// Сначала пробуем bcrypt (новый формат)
	if !IsLegacyPassword(hash) {
		err := VerifyPasswordBcrypt(password, hash)
		if err != nil {
			// Normalize error to avoid leaking low-level details
			return false, errors.New("bcrypt password verification failed")
		}
		return false, nil
	}

	// Если это legacy формат, проверяем HMAC
	err := VerifyPasswordLegacy(password, hash, legacySecretKey)
	if err != nil {
		return true, errors.New("legacy password verification failed")
	}

	return true, nil
}

// HashPassword - Deprecated wrapper for backward compatibility.
// Deprecated: This function is deprecated and will be removed. Use HashPasswordBcrypt instead.
func HashPassword(password, secretKey string) (string, error) {
	return HashPasswordLegacy(password, secretKey)
}
