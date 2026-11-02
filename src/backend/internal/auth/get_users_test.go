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

func TestService_GetUsers(t *testing.T) {
	t.Parallel()
	adminUser := auth.User{
		ID:       1,
		Username: "admin",
		Name:     "Admin User",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{1, 2, 3},
	}

	regularUser := auth.User{
		ID:       2,
		Username: "regular",
		Name:     "Regular User",
		Roles:    auth.UserRoles{auth.UserRoleUser},
		Regions:  region.Regions{1},
	}

	allUsers := []auth.User{
		{
			ID:       1,
			Username: "admin",
			Name:     "Admin User",
			Roles:    auth.UserRoles{auth.UserRoleAdmin},
			Regions:  region.Regions{1, 2, 3},
		},
		{
			ID:       2,
			Username: "user1",
			Name:     "User One",
			Roles:    auth.UserRoles{auth.UserRoleUser},
			Regions:  region.Regions{1},
		},
		{
			ID:       3,
			Username: "user2",
			Name:     "User Two",
			Roles:    auth.UserRoles{auth.UserRoleUser},
			Regions:  region.Regions{2},
		},
	}

	tests := []struct {
		name           string
		stored         []auth.User
		contextUser    auth.User
		failList       error
		expectedUsers  []auth.User
		expectedError  string
		expectedReason apperror.Reason
	}{
		{
			name:          "successful get all users",
			stored:        allUsers,
			contextUser:   adminUser,
			expectedUsers: allUsers,
		},
		{
			name:          "successful get users - empty list",
			contextUser:   adminUser,
			expectedUsers: []auth.User{},
		},
		{
			name:           "error: non-admin user",
			stored:         allUsers,
			contextUser:    regularUser,
			expectedReason: apperror.ReasonAdminRequired,
		},
		{
			name:          "error: repository error",
			contextUser:   adminUser,
			failList:      errors.New("database error"),
			expectedError: "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository(tt.stored...)
			repo.failList = tt.failList
			svc := newAuthService(t, repo)

			ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
				UserID:   tt.contextUser.ID,
				Username: tt.contextUser.Username,
				Roles:    tt.contextUser.Roles,
				Regions:  tt.contextUser.Regions,
				Name:     tt.contextUser.Name,
			})

			users, err := svc.GetUsers(ctx)

			if tt.expectedError != "" || tt.expectedReason != "" {
				require.Error(t, err)
				assertFailure(t, err, tt.expectedReason, tt.expectedError)
				assert.Nil(t, users)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedUsers, users)
			}
		})
	}
}

func TestService_GetUsers_NoContext(t *testing.T) {
	t.Parallel()
	repo := newFakeRepository()
	svc := newAuthService(t, repo)

	// Use context without user info
	users, err := svc.GetUsers(t.Context())

	require.Error(t, err)
	assertFailure(t, err, apperror.ReasonAuthenticationRequired, "")
	assert.Nil(t, users)
}
