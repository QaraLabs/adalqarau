package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	authService "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_SearchUsers(t *testing.T) {
	t.Parallel()

	const secretKey = "test-secret-key"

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

	tests := []struct {
		name          string
		search        string
		role          auth.UserRole
		contextUser   auth.User
		mockSetup     func(*mocks.RepositoryMock, context.Context)
		expectedUsers []auth.User
		expectedError string
	}{
		{
			name:        "successful search by name",
			search:      "Doe",
			role:        auth.UserRoleUnspecified,
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.SearchUsersMock.When(ctx, "Doe", auth.UserRoleUnspecified).
					Then(searchResults, nil)
			},
			expectedUsers: searchResults,
		},
		{
			name:        "successful search by role",
			search:      "",
			role:        auth.UserRoleUser,
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.SearchUsersMock.When(ctx, "", auth.UserRoleUser).Then(searchResults, nil)
			},
			expectedUsers: searchResults,
		},
		{
			name:        "successful search with both filters",
			search:      "john",
			role:        auth.UserRoleAdmin,
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.SearchUsersMock.When(ctx, "john", auth.UserRoleAdmin).Then([]auth.User{}, nil)
			},
			expectedUsers: []auth.User{},
		},
		{
			name:        "successful search - empty results",
			search:      "nonexistent",
			role:        auth.UserRoleUnspecified,
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.SearchUsersMock.When(ctx, "nonexistent", auth.UserRoleUnspecified).
					Then([]auth.User{}, nil)
			},
			expectedUsers: []auth.User{},
		},
		{
			name:          "error: non-admin user",
			search:        "test",
			role:          auth.UserRoleUnspecified,
			contextUser:   regularUser,
			mockSetup:     func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError: "Доступ запрещен: требуется администраторские права",
		},
		{
			name:        "error: repository error",
			search:      "test",
			role:        auth.UserRoleUnspecified,
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.SearchUsersMock.When(ctx, "test", auth.UserRoleUnspecified).
					Then(nil, errors.New("database error"))
			},
			expectedError: "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := mocks.NewRepositoryMock(t)
			svc := authService.NewAuthService(db.New(newRepositoryDB(repo)), secretKey, nil)

			ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
				UserID:   tt.contextUser.ID,
				Username: tt.contextUser.Username,
				Roles:    tt.contextUser.Roles,
				Regions:  tt.contextUser.Regions,
				Name:     tt.contextUser.Name,
			})

			if tt.mockSetup != nil {
				tt.mockSetup(repo, ctx)
			}

			users, err := svc.SearchUsers(ctx, tt.search, tt.role)

			if tt.expectedError != "" {
				require.Error(t, err)
				var he *human_error.HumanError
				if errors.As(err, &he) {
					assert.Contains(t, he.Description(), tt.expectedError)
				} else {
					assert.Contains(t, err.Error(), tt.expectedError)
				}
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

	const secretKey = "test-secret-key"

	repo := mocks.NewRepositoryMock(t)
	svc := authService.NewAuthService(db.New(newRepositoryDB(repo)), secretKey, nil)

	// Use context without user info
	users, err := svc.SearchUsers(t.Context(), "test", auth.UserRoleUnspecified)

	require.Error(t, err)
	var he *human_error.HumanError
	require.True(t, errors.As(err, &he))
	assert.Contains(t, he.Description(), "Доступ запрещен")
	assert.Nil(t, users)
}
