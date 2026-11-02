package auth_test

import (
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_DeleteUser(t *testing.T) {
	t.Parallel()
	targetUser := auth.User{
		ID:       1,
		Username: "targetuser",
		Name:     "Target User",
		Roles:    auth.UserRoles{auth.UserRoleUser},
		Regions:  region.Regions{1, 2},
	}

	adminUser := auth.User{
		ID:       2,
		Username: "admin",
		Name:     "Admin User",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{1, 2, 3},
	}

	regularUser := auth.User{
		ID:       3,
		Username: "regular",
		Name:     "Regular User",
		Roles:    auth.UserRoles{auth.UserRoleUser},
		Regions:  region.Regions{1},
	}

	tests := []struct {
		name           string
		username       string
		contextUser    auth.User
		failLookup     error
		failWrite      error
		wantDeleted    bool
		expectedError  string
		expectedReason apperror.Reason
	}{
		{
			name:        "successful user deletion",
			username:    "targetuser",
			contextUser: adminUser,
			wantDeleted: true,
		},
		{
			name:           "error: empty username",
			username:       "",
			contextUser:    adminUser,
			expectedReason: apperror.ReasonUsernameRequired,
		},
		{
			name:           "error: whitespace username",
			username:       "   ",
			contextUser:    adminUser,
			expectedReason: apperror.ReasonUsernameRequired,
		},
		{
			name:           "error: non-admin user",
			username:       "targetuser",
			contextUser:    regularUser,
			expectedReason: apperror.ReasonAdminRequired,
		},
		{
			name:           "error: self-deletion attempt",
			username:       "admin",
			contextUser:    adminUser,
			expectedReason: apperror.ReasonSelfDeletionForbidden,
		},
		{
			name:           "error: user not found",
			username:       "nonexistent",
			contextUser:    adminUser,
			expectedReason: apperror.ReasonUserNotFound,
		},
		{
			name:          "error: lookup fails",
			username:      "targetuser",
			contextUser:   adminUser,
			failLookup:    errors.New("user not found"),
			expectedError: "user not found",
		},
		{
			name:          "error: delete fails",
			username:      "targetuser",
			contextUser:   adminUser,
			failWrite:     errors.New("database error"),
			expectedError: "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository(targetUser, adminUser, regularUser)
			repo.failLookup, repo.failWrite = tt.failLookup, tt.failWrite
			svc := newAuthService(t, repo)

			ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
				UserID:   tt.contextUser.ID,
				Username: tt.contextUser.Username,
				Roles:    tt.contextUser.Roles,
				Regions:  tt.contextUser.Regions,
				Name:     tt.contextUser.Name,
			})

			err := svc.DeleteUser(ctx, tt.username)

			if tt.expectedError != "" || tt.expectedReason != "" {
				require.Error(t, err)
				assertFailure(t, err, tt.expectedReason, tt.expectedError)
			} else {
				require.NoError(t, err)
			}
			_, targetRemains := repo.user("targetuser")
			assert.Equal(t, !tt.wantDeleted, targetRemains)
			_, adminRemains := repo.user("admin")
			assert.True(t, adminRemains, "no case may delete the acting admin")
		})
	}
}

func TestService_DeleteUser_NoContext(t *testing.T) {
	t.Parallel()
	repo := newFakeRepository(auth.User{ID: 1, Username: "targetuser"})
	svc := newAuthService(t, repo)

	// Use context without user info
	err := svc.DeleteUser(t.Context(), "targetuser")

	require.Error(t, err)
	assertFailure(t, err, apperror.ReasonAuthenticationRequired, "")
	_, remains := repo.user("targetuser")
	assert.True(t, remains)
}
