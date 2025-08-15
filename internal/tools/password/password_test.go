package password_test

import (
	"strings"
	"testing"

	"github.com/DACA-Project/daca-api/internal/tools/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecretKey = "test-secret-key"

func TestHashPasswordBcrypt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		password string
		wantErr  bool
		errMsg   string
	}{
		{
			name:     "valid password",
			password: "password123",
			wantErr:  false,
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  true,
			errMsg:   "password cannot be empty",
		},
		{
			name:     "long password (72 bytes - bcrypt limit)",
			password: strings.Repeat("a", 72),
			wantErr:  false,
		},
		{
			name:     "too long password (>72 bytes)",
			password: strings.Repeat("a", 100),
			wantErr:  true,
			errMsg:   "password length exceeds 72 bytes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			hash, err := password.HashPasswordBcrypt(tt.password)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
				assert.Empty(t, hash)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, hash)
				assert.True(t, strings.HasPrefix(hash, "$2a$12$"), "bcrypt hash should start with $2a$12$")
			}
		})
	}
}

func TestVerifyPasswordBcrypt(t *testing.T) {
	t.Parallel()

	testPassword := "test-password"
	baseHash, err := password.HashPasswordBcrypt(testPassword)
	require.NoError(t, err)

	tests := []struct {
		name     string
		password string
		hash     string
		wantErr  bool
	}{
		{
			name:     "correct password",
			password: testPassword,
			hash:     baseHash,
			wantErr:  false,
		},
		{
			name:     "incorrect password",
			password: "wrong-password",
			hash:     baseHash,
			wantErr:  true,
		},
		{
			name:     "empty password",
			password: "",
			hash:     baseHash,
			wantErr:  true,
		},
		{
			name:     "invalid hash",
			password: testPassword,
			hash:     "invalid-hash",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// use a local copy to avoid races over the shared 'err' var
			locErr := password.VerifyPasswordBcrypt(tt.password, tt.hash)

			if tt.wantErr {
				require.Error(t, locErr)
			} else {
				require.NoError(t, locErr)
			}
		})
	}
}

func TestIsLegacyPassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		hash     string
		expected bool
	}{
		{
			name:     "legacy HMAC hash",
			hash:     "f4f64eefefb35847c7e5060aa5969be641d9359c422dac059c0774edcb98b645", // 64 chars
			expected: true,
		},
		{
			name:     "bcrypt hash",
			hash:     "$2a$12$abcdefghijklmnopqrstuvwxyz1234567890ABCDEFGHIJKLMNOPQR",
			expected: false,
		},
		{
			name:     "short hash",
			hash:     "short",
			expected: false,
		},
		{
			name:     "empty hash",
			hash:     "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := password.IsLegacyPassword(tt.hash)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHashPasswordLegacy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		password  string
		secretKey string
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "valid password and secret",
			password:  "password123",
			secretKey: "test-secret",
			wantErr:   false,
		},
		{
			name:      "empty password",
			password:  "",
			secretKey: "test-secret",
			wantErr:   true,
			errMsg:    "password cannot be empty",
		},
		{
			name:      "empty secret key",
			password:  "password123",
			secretKey: "",
			wantErr:   true,
			errMsg:    "secret key cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			hash, err := password.HashPasswordLegacy(tt.password, tt.secretKey)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Equal(t, tt.errMsg, err.Error())
				}
				assert.Empty(t, hash)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, hash)
				assert.Len(t, hash, 64, "HMAC hash should be 64 characters")

				// Test deterministic behavior
				hash2, err2 := password.HashPasswordLegacy(tt.password, tt.secretKey)
				require.NoError(t, err2)
				assert.Equal(t, hash, hash2)
			}
		})
	}
}

func TestVerifyPasswordHybrid(t *testing.T) {
	t.Parallel()

	testPassword := "test-password"

	// Create bcrypt hash
	bcryptHash, err1 := password.HashPasswordBcrypt(testPassword)
	require.NoError(t, err1)

	// Create legacy hash
	legacyHash, err2 := password.HashPasswordLegacy(testPassword, testSecretKey)
	require.NoError(t, err2)

	tests := []struct {
		name           string
		password       string
		hash           string
		expectedLegacy bool
		wantErr        bool
	}{
		{
			name:           "bcrypt hash verification",
			password:       testPassword,
			hash:           bcryptHash,
			expectedLegacy: false,
			wantErr:        false,
		},
		{
			name:           "legacy hash verification",
			password:       testPassword,
			hash:           legacyHash,
			expectedLegacy: true,
			wantErr:        false,
		},
		{
			name:           "wrong password for bcrypt",
			password:       "wrong-password",
			hash:           bcryptHash,
			expectedLegacy: false,
			wantErr:        true,
		},
		{
			name:           "wrong password for legacy",
			password:       "wrong-password",
			hash:           legacyHash,
			expectedLegacy: true,
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			isLegacy, locErr := password.VerifyPasswordHybrid(tt.password, tt.hash, testSecretKey)

			if tt.wantErr {
				require.Error(t, locErr)
			} else {
				require.NoError(t, locErr)
				assert.Equal(t, tt.expectedLegacy, isLegacy)
			}
		})
	}
}

// Legacy tests (keeping for backward compatibility).
func TestHashPassword(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		password  string
		secretKey string
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "valid password and secret",
			password:  "password123",
			secretKey: "test-secret",
			wantErr:   false,
		},
		{
			name:      "empty password",
			password:  "",
			secretKey: "test-secret",
			wantErr:   true,
			errMsg:    "password cannot be empty",
		},
		{
			name:      "empty secret key",
			password:  "password123",
			secretKey: "",
			wantErr:   true,
			errMsg:    "secret key cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			hash, err := password.HashPassword(tt.password, tt.secretKey)

			if tt.wantErr {
				require.Error(t, err)
				if tt.errMsg != "" {
					assert.Equal(t, tt.errMsg, err.Error())
				}
				assert.Empty(t, hash)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, hash)

				// Test that the same input produces the same hash
				hash2, err2 := password.HashPassword(tt.password, tt.secretKey)
				require.NoError(t, err2)
				assert.Equal(t, hash, hash2)
			}
		})
	}
}
