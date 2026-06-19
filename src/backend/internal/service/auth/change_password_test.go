package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	authService "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth/mocks"
	human_error "github.com/QaraLabs/adalqarau/src/backend/internal/tools/human_error"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/password"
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
				// Stored hashed current password in DB (bcrypt)
				bcryptOld, _ := password.HashPasswordBcrypt("old_password")
				// New password hash will be generated inside service using bcrypt; we can't predict its value,
				// so we accept any string by using Set with an inspector to validate inputs partially.

				// Mock GetUserByUsername to return user with bcrypt password
				dbUser := testUser
				dbUser.Password = bcryptOld
				repo.GetUserByUsernameMock.When(ctx, "testuser").Then(dbUser, nil)

				// Allow UpdateUserPassword to be called with any hash for this user
				repo.UpdateUserPasswordMock.Set(
					func(callCtx context.Context, userID int32, passwordHash string) error {
						assert.Equal(t, ctx, callCtx)
						assert.Equal(t, int32(1), userID)
						assert.NotEmpty(t, passwordHash)
						return nil
					},
				)
			},
		},
		{
			name:            "successful admin changing user password",
			username:        "testuser",
			currentPassword: "", // Admin doesn't need current password
			newPassword:     "new_admin_password123",
			contextUser:     adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				// Admin changes other's password: Get user by username, no need to verify current
				repo.GetUserByUsernameMock.When(ctx, "testuser").Then(testUser, nil)
				repo.UpdateUserPasswordMock.Set(
					func(callCtx context.Context, userID int32, passwordHash string) error {
						assert.Equal(t, ctx, callCtx)
						assert.Equal(t, int32(1), userID)
						assert.NotEmpty(t, passwordHash)
						return nil
					},
				)
			},
		},
		{
			name:            "error: short password",
			username:        "",
			currentPassword: "old_password",
			newPassword:     "short",
			contextUser:     testUser,
			mockSetup:       func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError:   "Новый пароль должен содержать минимум 12 символов",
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
				// DB stores bcrypt hash for real current password, provided is wrong
				bcryptOld, _ := password.HashPasswordBcrypt("old_password")
				dbUser := testUser
				dbUser.Password = bcryptOld
				repo.GetUserByUsernameMock.When(ctx, "testuser").Then(dbUser, nil)
			},
			expectedError: "Неверный текущий пароль",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := mocks.NewRepositoryMock(t)
			svc := authService.NewAuthService(db.New(newRepositoryDB(repo)), secretKey, nil)

			// Create context with user info
			ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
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
				var he *human_error.HumanError
				if errors.As(err, &he) {
					assert.Contains(t, he.Description(), tt.expectedError)
				} else {
					assert.Contains(t, err.Error(), tt.expectedError)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}
