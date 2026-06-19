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

func TestService_AdminChangePassword(t *testing.T) {
	t.Parallel()

	const secretKey = "test-secret-key"

	targetUser := auth.User{
		ID:       1,
		Username: "targetuser",
		Password: "hashed_password",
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
		name          string
		username      string
		newPassword   string
		contextUser   auth.User
		mockSetup     func(*mocks.RepositoryMock, context.Context)
		expectedError string
	}{
		{
			name:        "successful admin password change",
			username:    "targetuser",
			newPassword: "newpassword123",
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.GetUserByUsernameMock.When(ctx, "targetuser").Then(targetUser, nil)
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
			name:          "error: password too short",
			username:      "targetuser",
			newPassword:   "short",
			contextUser:   adminUser,
			mockSetup:     func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError: "Новый пароль должен содержать минимум 12 символов",
		},
		{
			name:          "error: password only whitespace",
			username:      "targetuser",
			newPassword:   "           ",
			contextUser:   adminUser,
			mockSetup:     func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError: "Новый пароль должен содержать минимум 12 символов",
		},
		{
			name:          "error: empty username",
			username:      "",
			newPassword:   "newpassword123",
			contextUser:   adminUser,
			mockSetup:     func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError: "Имя пользователя обязательно",
		},
		{
			name:          "error: whitespace username",
			username:      "   ",
			newPassword:   "newpassword123",
			contextUser:   adminUser,
			mockSetup:     func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError: "Имя пользователя обязательно",
		},
		{
			name:          "error: non-admin user",
			username:      "targetuser",
			newPassword:   "newpassword123",
			contextUser:   regularUser,
			mockSetup:     func(_ *mocks.RepositoryMock, _ context.Context) {},
			expectedError: "Доступ запрещен: требуются права администратора",
		},
		{
			name:        "error: user not found",
			username:    "nonexistent",
			newPassword: "newpassword123",
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.GetUserByUsernameMock.When(ctx, "nonexistent").
					Then(auth.User{}, errors.New("user not found"))
			},
			expectedError: "user not found",
		},
		{
			name:        "error: update password fails",
			username:    "targetuser",
			newPassword: "newpassword123",
			contextUser: adminUser,
			mockSetup: func(repo *mocks.RepositoryMock, ctx context.Context) {
				repo.GetUserByUsernameMock.When(ctx, "targetuser").Then(targetUser, nil)
				repo.UpdateUserPasswordMock.Set(
					func(_ context.Context, _ int32, _ string) error {
						return errors.New("database error")
					},
				)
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

			err := svc.AdminChangePassword(ctx, tt.username, tt.newPassword)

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

func TestService_AdminChangePassword_NoContext(t *testing.T) {
	t.Parallel()

	const secretKey = "test-secret-key"

	repo := mocks.NewRepositoryMock(t)
	svc := authService.NewAuthService(db.New(newRepositoryDB(repo)), secretKey, nil)

	// Use context without user info
	err := svc.AdminChangePassword(t.Context(), "targetuser", "newpassword123")

	require.Error(t, err)
	var he *human_error.HumanError
	require.True(t, errors.As(err, &he))
	assert.Contains(t, he.Description(), "Доступ запрещен")
}
