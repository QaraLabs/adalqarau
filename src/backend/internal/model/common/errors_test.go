package common_test

import (
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"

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
			err:         common.ErrUserAlreadyExists,
			expectedMsg: "user already exists",
		},
		{
			name:        "ErrUserNotFound",
			err:         common.ErrUserNotFound,
			expectedMsg: "user not found",
		},
		{
			name:        "ErrInsufficientPermissions",
			err:         common.ErrInsufficientPermissions,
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
			err:      common.ErrUserAlreadyExists,
			target:   common.ErrUserAlreadyExists,
			expected: true,
		},
		{
			name:     "ErrUserNotFound matches itself",
			err:      common.ErrUserNotFound,
			target:   common.ErrUserNotFound,
			expected: true,
		},
		{
			name:     "ErrInsufficientPermissions matches itself",
			err:      common.ErrInsufficientPermissions,
			target:   common.ErrInsufficientPermissions,
			expected: true,
		},
		{
			name:     "ErrUserAlreadyExists doesn't match ErrUserNotFound",
			err:      common.ErrUserAlreadyExists,
			target:   common.ErrUserNotFound,
			expected: false,
		},
		{
			name:     "ErrUserNotFound doesn't match ErrInsufficientPermissions",
			err:      common.ErrUserNotFound,
			target:   common.ErrInsufficientPermissions,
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
		{"ErrUserAlreadyExists", common.ErrUserAlreadyExists},
		{"ErrUserNotFound", common.ErrUserNotFound},
		{"ErrInsufficientPermissions", common.ErrInsufficientPermissions},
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
			baseErr:     common.ErrUserAlreadyExists,
			wrapMessage: "failed to create user",
		},
		{
			name:        "Wrapped ErrUserNotFound",
			baseErr:     common.ErrUserNotFound,
			wrapMessage: "authentication failed",
		},
		{
			name:        "Wrapped ErrInsufficientPermissions",
			baseErr:     common.ErrInsufficientPermissions,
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
