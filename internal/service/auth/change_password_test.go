package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/region"
	authService "github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/DACA-Project/daca-api/internal/service/auth/mocks"
	"github.com/DACA-Project/daca-api/internal/tools/contextinfo"
	"github.com/DACA-Project/daca-api/internal/tools/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_ChangePassword(t *testing.T) {
	t.Parallel()

	const secretKey = "test-secret-key"

	testUser := auth.User{
		ID:       1,
		Username: "testuser",
		Password: "hashed_old_password",
		Name:     "Test User",
		Roles:    auth.UserRoles{auth.UserRoleUser},
		Regions:  region.Regions{1, 2},
	}

	adminUser := auth.User{
		ID:       2,
		Username: "admin",
		Password: "hashed_admin_password",
		Name:     "Admin User",
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
		Regions:  region.Regions{1, 2, 3},
	}

	tests := []struct {
		name            string
		username        string
		currentPassword string
		newPassword     string
		contextUser     auth.User
		mockSetup       func(*mocks.RepositoryMock, context.Context)
		expectedError   string
	}{
		{
			name:            "successful own password change",
			username:        "", // Empty means changing own password
			currentPassword: "old_password",
			newPassword:     "new_password123",
			contextUser:     testUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				// Calculate expected password hashes
				currentPasswordHash, _ := password.HashPassword("old_password", secretKey)
				newPasswordHash, _ := password.HashPassword("new_password123", secretKey)

				// Mock GetUserByUsername to get user info
				repo.GetUserByUsernameMock.When(ctx, "testuser").Then(testUser, nil)
				// Mock GetUser for current password verification
				repo.GetUserMock.When(ctx, "testuser", currentPasswordHash).Then(testUser, nil)
				// Mock UpdateUserPassword
				repo.UpdateUserPasswordMock.When(ctx, int32(1), newPasswordHash).Then(nil)
			},
		},
		{
			name:            "successful admin changing user password",
			username:        "testuser",
			currentPassword: "", // Admin doesn't need current password
			newPassword:     "new_admin_password123",
			contextUser:     adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				// Calculate expected password hash
				newPasswordHash, _ := password.HashPassword("new_admin_password123", secretKey)

				// Mock GetUserByUsername to get target user info
				repo.GetUserByUsernameMock.When(ctx, "testuser").Then(testUser, nil)
				// Mock UpdateUserPassword
				repo.UpdateUserPasswordMock.When(ctx, int32(1), newPasswordHash).Then(nil)
			},
		},
		{
			name:            "error: short password",
			username:        "",
			currentPassword: "old_password",
			newPassword:     "short",
			contextUser:     testUser,
			mockSetup:       func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError:   "Новый пароль должен содержать минимум 8 символов",
		},
		{
			name:            "error: user changing another user password without admin rights",
			username:        "anotheruser",
			currentPassword: "old_password",
			newPassword:     "new_password123",
			contextUser:     testUser,
			mockSetup:       func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError:   "можно изменить только собственный пароль или требуется администраторские права",
		},
		{
			name:            "error: missing current password for own password change",
			username:        "",
			currentPassword: "",
			newPassword:     "new_password123",
			contextUser:     testUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.GetUserByUsernameMock.When(ctx, "testuser").Then(testUser, nil)
			},
			expectedError: "Текущий пароль обязателен для смены собственного пароля",
		},
		{
			name:            "error: wrong current password",
			username:        "",
			currentPassword: "wrong_password",
			newPassword:     "new_password123",
			contextUser:     testUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				// Calculate wrong password hash
				wrongPasswordHash, _ := password.HashPassword("wrong_password", secretKey)

				repo.GetUserByUsernameMock.When(ctx, "testuser").Then(testUser, nil)
				// Mock GetUser with wrong password hash - should fail
				repo.GetUserMock.When(ctx, "testuser", wrongPasswordHash).
					Then(auth.User{}, errors.New("user not found"))
			},
			expectedError: "user not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := mocks.NewRepositoryMock(t)
			svc := authService.NewAuthService(repo, secretKey)

			// Create context with user info
			ctx := contextinfo.SetContextInfo(t.Context(), contextinfo.ContextInfo{
				Username: tt.contextUser.Username,
				Roles:    tt.contextUser.Roles,
				Regions:  tt.contextUser.Regions,
				Name:     tt.contextUser.Name,
			})

			if tt.mockSetup != nil {
				tt.mockSetup(repo, ctx)
			}

			err := svc.ChangePassword(ctx, tt.username, tt.currentPassword, tt.newPassword)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
