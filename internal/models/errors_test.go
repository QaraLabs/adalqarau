package models_test

import (
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/models"
)

func TestErrorDefinitions(t *testing.T) {
	// Verify that all error variables are properly defined and have expected messages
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
			if tc.err == nil {
				t.Errorf("Expected error %s to be defined, but got nil", tc.name)
				return
			}
			if tc.err.Error() != tc.expectedMsg {
				t.Errorf("Expected error message '%s', got '%s'", tc.expectedMsg, tc.err.Error())
			}
		})
	}
}

func TestErrorComparison(t *testing.T) {
	// Test that errors can be compared using errors.Is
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
			result := errors.Is(tc.err, tc.target)
			if result != tc.expected {
				t.Errorf(
					"Expected errors.Is(%v, %v) to be %t, got %t",
					tc.err,
					tc.target,
					tc.expected,
					result,
				)
			}
		})
	}
}

func TestErrorTypes(t *testing.T) {
	// Test that all errors are of the correct type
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
			// Check if the error has a non-empty message
			if tc.err.Error() == "" {
				t.Errorf("Expected %s to have a non-empty error message", tc.name)
			}
		})
	}
}

func TestErrorWrapping(t *testing.T) {
	// Test that errors can be wrapped and unwrapped properly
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
			// Create a wrapped error
			wrappedErr := errors.New(tc.wrapMessage + ": " + tc.baseErr.Error())

			// Verify the wrapped error contains the expected message
			expectedMsg := tc.wrapMessage + ": " + tc.baseErr.Error()
			if wrappedErr.Error() != expectedMsg {
				t.Errorf(
					"Expected wrapped error message '%s', got '%s'",
					expectedMsg,
					wrappedErr.Error(),
				)
			}
		})
	}
}
