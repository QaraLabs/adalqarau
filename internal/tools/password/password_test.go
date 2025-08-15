package password_test

import (
	"testing"

	"github.com/DACA-Project/daca-api/internal/tools/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashPassword(t *testing.T) {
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
		{
			name:      "consistent hash generation",
			password:  "test-password",
			secretKey: "test-key",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

func TestHashPasswordDeterministic(t *testing.T) {
	pwd := "test-password"
	secretKey := "test-secret"

	hash1, err1 := password.HashPassword(pwd, secretKey)
	require.NoError(t, err1)

	hash2, err2 := password.HashPassword(pwd, secretKey)
	require.NoError(t, err2)

	assert.Equal(t, hash1, hash2, "Hash should be deterministic")
}

func TestHashPasswordDifferentInputs(t *testing.T) {
	secretKey := "test-secret"

	hash1, err1 := password.HashPassword("password1", secretKey)
	require.NoError(t, err1)

	hash2, err2 := password.HashPassword("password2", secretKey)
	require.NoError(t, err2)

	assert.NotEqual(t, hash1, hash2, "Different passwords should produce different hashes")
}
