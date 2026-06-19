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

func TestService_GetUsers(t *testing.T) {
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
		name          string
		contextUser   auth.User
		mockSetup     func(*mocks.RepositoryMock, context.Context)
		expectedUsers []auth.User
		expectedError string
	}{
		{
			name:        "successful get all users",
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.GetAllUsersMock.When(ctx).Then(allUsers, nil)
			},
			expectedUsers: allUsers,
		},
		{
			name:        "successful get users - empty list",
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.GetAllUsersMock.When(ctx).Then([]auth.User{}, nil)
			},
			expectedUsers: []auth.User{},
		},
		{
			name:          "error: non-admin user",
			contextUser:   regularUser,
			mockSetup:     func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError: "Доступ запрещен: требуются права администратора",
		},
		{
			name:        "error: repository error",
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.GetAllUsersMock.When(ctx).Then(nil, errors.New("database error"))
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

			users, err := svc.GetUsers(ctx)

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

func TestService_GetUsers_NoContext(t *testing.T) {
	t.Parallel()

	const secretKey = "test-secret-key"

	repo := mocks.NewRepositoryMock(t)
	svc := authService.NewAuthService(db.New(newRepositoryDB(repo)), secretKey, nil)

	// Use context without user info
	users, err := svc.GetUsers(t.Context())

	require.Error(t, err)
	var he *human_error.HumanError
	require.True(t, errors.As(err, &he))
	assert.Contains(t, he.Description(), "Доступ запрещен")
	assert.Nil(t, users)
}
