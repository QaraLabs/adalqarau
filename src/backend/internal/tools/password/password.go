package password

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const (
	// BcryptCost - рекомендуемая стоимость для bcrypt.
	BcryptCost = 12
	MaxLength  = 72
)

// HashPasswordBcrypt generates a secure password hash using bcrypt.
// This is the recommended method for new password hashing.
func HashPasswordBcrypt(password string) (string, error) {
	const op = "password.HashPasswordBcrypt"

	if password == "" {
		return "", fmt.Errorf("%s: %w", op, errors.New("password cannot be empty"))
	}
	// bcrypt has a 72-byte input limit; beyond that the extra bytes are ignored.
	// We enforce this to prevent surprising behavior.
	if len([]byte(password)) > MaxLength {
		return "", fmt.Errorf("%s: %w", op, errors.New("password length exceeds 72 bytes"))
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return "", fmt.Errorf("%s: failed to hash password with bcrypt: %w", op, err)
	}

	return string(hash), nil
}

// VerifyPasswordBcrypt verifies a password against a bcrypt hash.
func VerifyPasswordBcrypt(password, hash string) error {
	const op = "password.VerifyPasswordBcrypt"

	if password == "" {
		return fmt.Errorf("%s: %w", op, errors.New("password cannot be empty"))
	}
	if !strings.HasPrefix(hash, "$2") {
		return fmt.Errorf("%s: %w", op, errors.New("invalid bcrypt hash"))
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
