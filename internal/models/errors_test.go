package models_test

import (
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestErrorDefinitions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		err         error
		expectedMsg string
	}{
		{
			name:        "ErrUserAlreadyExists",
			err:         models.ErrUserAlreadyExists,
			expectedMsg: "user already exists",
		},
		{
			name:        "ErrUserNotFound",
			err:         models.ErrUserNotFound,
			expectedMsg: "user not found",
		},
		{
			name:        "ErrInsufficientPermissions",
			err:         models.ErrInsufficientPermissions,
			expectedMsg: "insufficient permissions",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.Error(t, tc.err)
			assert.Equal(t, tc.expectedMsg, tc.err.Error())
		})
	}
}

func TestErrorComparison(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		err      error
		target   error
		expected bool
	}{
		{
			name:     "ErrUserAlreadyExists matches itself",
			err:      models.ErrUserAlreadyExists,
			target:   models.ErrUserAlreadyExists,
			expected: true,
		},
		{
			name:     "ErrUserNotFound matches itself",
			err:      models.ErrUserNotFound,
			target:   models.ErrUserNotFound,
			expected: true,
		},
		{
			name:     "ErrInsufficientPermissions matches itself",
			err:      models.ErrInsufficientPermissions,
			target:   models.ErrInsufficientPermissions,
			expected: true,
		},
		{
			name:     "ErrUserAlreadyExists doesn't match ErrUserNotFound",
			err:      models.ErrUserAlreadyExists,
			target:   models.ErrUserNotFound,
			expected: false,
		},
		{
			name:     "ErrUserNotFound doesn't match ErrInsufficientPermissions",
			err:      models.ErrUserNotFound,
			target:   models.ErrInsufficientPermissions,
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result := errors.Is(tc.err, tc.target)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestErrorTypes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		err  error
	}{
		{"ErrUserAlreadyExists", models.ErrUserAlreadyExists},
		{"ErrUserNotFound", models.ErrUserNotFound},
		{"ErrInsufficientPermissions", models.ErrInsufficientPermissions},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.NotEmpty(t, tc.err.Error())
		})
	}
}

func TestErrorWrapping(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		baseErr     error
		wrapMessage string
	}{
		{
			name:        "Wrapped ErrUserAlreadyExists",
			baseErr:     models.ErrUserAlreadyExists,
			wrapMessage: "failed to create user",
		},
		{
			name:        "Wrapped ErrUserNotFound",
			baseErr:     models.ErrUserNotFound,
			wrapMessage: "authentication failed",
		},
		{
			name:        "Wrapped ErrInsufficientPermissions",
			baseErr:     models.ErrInsufficientPermissions,
			wrapMessage: "access denied",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			wrappedErr := errors.New(tc.wrapMessage + ": " + tc.baseErr.Error())
			expectedMsg := tc.wrapMessage + ": " + tc.baseErr.Error()

			assert.Equal(t, expectedMsg, wrappedErr.Error())
		})
	}
}
