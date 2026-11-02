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

func TestService_SearchUsers(t *testing.T) {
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

	searchResults := []auth.User{
		{
			ID:       3,
			Username: "john",
			Name:     "John Doe",
			Roles:    auth.UserRoles{auth.UserRoleUser},
			Regions:  region.Regions{1},
		},
		{
			ID:       4,
			Username: "jane",
			Name:     "Jane Doe",
			Roles:    auth.UserRoles{auth.UserRoleUser},
			Regions:  region.Regions{2},
		},
	}

	// Stored next to the matches so that a dropped filter returns too much.
	otherAdmin := auth.User{
		ID:       5,
		Username: "root",
		Name:     "Root Operator",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{1},
	}

	tests := []struct {
		name           string
		search         string
		role           auth.UserRole
		contextUser    auth.User
		failSearch     error
		expectedUsers  []auth.User
		expectedError  string
		expectedReason apperror.Reason
	}{
		{
			name:          "successful search by name",
			search:        "Doe",
			role:          auth.UserRoleUnspecified,
			contextUser:   adminUser,
			expectedUsers: searchResults,
		},
		{
			name:          "successful search by role",
			search:        "",
			role:          auth.UserRoleUser,
			contextUser:   adminUser,
			expectedUsers: searchResults,
		},
		{
			name:          "successful search with both filters",
			search:        "john",
			role:          auth.UserRoleAdmin,
			contextUser:   adminUser,
			expectedUsers: []auth.User{},
		},
		{
			name:          "successful search - empty results",
			search:        "nonexistent",
			role:          auth.UserRoleUnspecified,
			contextUser:   adminUser,
			expectedUsers: []auth.User{},
		},
		{
			name:           "error: non-admin user",
			search:         "test",
			role:           auth.UserRoleUnspecified,
			contextUser:    regularUser,
			expectedReason: apperror.ReasonAdminRightsRequired,
		},
		{
			name:          "error: repository error",
			search:        "test",
			role:          auth.UserRoleUnspecified,
			contextUser:   adminUser,
			failSearch:    errors.New("database error"),
			expectedError: "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository(searchResults[0], searchResults[1], otherAdmin)
			repo.failSearch = tt.failSearch
			svc := newAuthService(t, repo)

			ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
				UserID:   tt.contextUser.ID,
				Username: tt.contextUser.Username,
				Roles:    tt.contextUser.Roles,
				Regions:  tt.contextUser.Regions,
				Name:     tt.contextUser.Name,
			})

			users, err := svc.SearchUsers(ctx, tt.search, tt.role)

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

func TestService_SearchUsers_NoContext(t *testing.T) {
	t.Parallel()
	repo := newFakeRepository()
	svc := newAuthService(t, repo)

	// Use context without user info
	users, err := svc.SearchUsers(t.Context(), "test", auth.UserRoleUnspecified)

	require.Error(t, err)
	assertFailure(t, err, apperror.ReasonAdminRightsRequired, "")
	assert.Nil(t, users)
}
