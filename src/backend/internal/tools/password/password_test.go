package password_test

import (
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
				assert.True(
					t,
					strings.HasPrefix(hash, "$2a$12$"),
					"bcrypt hash should start with $2a$12$",
				)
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
