package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"

	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	authservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_UpdateUserRegions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		username       string
		regions        region.Regions
		setupMock      func(repo *mocks.RepositoryMock)
		setupContext   func() context.Context
		expectedError  string
		expectedResult region.Regions
	}{
		{
			name:     "success_update_regions",
			username: "testuser",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
			},
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			setupMock: func(repo *mocks.RepositoryMock) {
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").Return(auth.User{
					ID:       1,
					Username: "testuser",
				}, nil)
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(1), region.Regions{region.Astana, region.Almaty, region.Shymkent}).
					Return(nil)
			},
			expectedResult: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
			},
		},
		{
			name:     "error_not_admin",
			username: "testuser",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
			},
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "user",
					Roles:    auth.UserRoles{auth.UserRoleUser},
				})
			},
			setupMock:     func(_ *mocks.RepositoryMock) {},
			expectedError: "Доступ запрещен: требуется администраторские права",
		},
		{
			name:     "success_self_update_regions",
			username: "viewer@example.com",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
			},
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "viewer@example.com",
					Roles:    auth.UserRoles{auth.UserRoleViewer},
				})
			},
			setupMock: func(repo *mocks.RepositoryMock) {
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "viewer@example.com").
					Return(auth.User{
						ID:       73,
						Username: "viewer@example.com",
					}, nil)
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(73), region.Regions{region.Astana, region.Almaty}).
					Return(nil)
			},
			expectedResult: region.Regions{
				region.Astana,
				region.Almaty,
			},
		},
		{
			name:     "error_empty_username",
			username: "",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
			},
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			setupMock:     func(_ *mocks.RepositoryMock) {},
			expectedError: "Имя пользователя обязательно",
		},
		{
			name:     "error_invalid_regions_out_of_range",
			username: "testuser",
			regions:  region.Regions{region.Region(999)}, // invalid region
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			setupMock:     func(_ *mocks.RepositoryMock) {},
			expectedError: "недопустим",
		},
		{
			name:     "success_update_unspecified_region",
			username: "testuser",
			regions:  region.Regions{region.Unspecified},
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			setupMock: func(repo *mocks.RepositoryMock) {
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").Return(auth.User{
					ID:       1,
					Username: "testuser",
				}, nil)
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(1), region.Regions{region.Unspecified}).
					Return(nil)
			},
			expectedResult: region.Regions{region.Unspecified},
		},
		{
			name:     "error_duplicate_regions",
			username: "testuser",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Astana,
			}, // duplicate region
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			setupMock:     func(_ *mocks.RepositoryMock) {},
			expectedError: "повторяется",
		},
		{
			name:     "success_update_empty_regions",
			username: "testuser",
			regions:  region.Regions{},
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			setupMock: func(repo *mocks.RepositoryMock) {
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").Return(auth.User{
					ID:       1,
					Username: "testuser",
				}, nil)
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(1), region.Regions{}).
					Return(nil)
			},
			expectedResult: region.Regions{},
		},
		{
			name:     "error_user_not_found",
			username: "nonexistent",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
			},
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			setupMock: func(repo *mocks.RepositoryMock) {
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "nonexistent").
					Return(auth.User{}, errors.New("user not found"))
			},
			expectedError: "user not found",
		},
		{
			name:     "error_repository_update_fails",
			username: "testuser",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
			},
			setupContext: func() context.Context {
				return context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			setupMock: func(repo *mocks.RepositoryMock) {
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").Return(auth.User{
					ID:       1,
					Username: "testuser",
				}, nil)
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(1), region.Regions{region.Astana, region.Almaty, region.Shymkent}).
					Return(errors.New("database error"))
			},
			expectedError: "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mc := minimock.NewController(t)

			repoMock := mocks.NewRepositoryMock(mc)
			tt.setupMock(repoMock)

			service := authservice.NewAuthService(
				db.New(newRepositoryDB(repoMock)),
				"test-secret",
				nil,
			)
			ctx := tt.setupContext()

			result, err := service.UpdateUserRegions(ctx, tt.username, tt.regions)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedResult, result)
			}
		})
	}
}

func TestValidateUserRegions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		regions       region.Regions
		expectedError string
	}{
		{
			name: "valid_regions",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
				region.Abai,
				region.Ulytau,
			},
		},
		{
			name:          "invalid_region",
			regions:       region.Regions{region.Region(999)},
			expectedError: "недопустим",
		},
		{
			name:    "empty_regions",
			regions: region.Regions{},
		},
		{
			name:    "unspecified_region",
			regions: region.Regions{region.Unspecified},
		},
		{
			name: "duplicate_regions",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Astana,
			},
			expectedError: "повторяется",
		},
		{
			name: "multiple_duplicates",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
				region.Almaty,
				region.Abai,
			},
			expectedError: "повторяется",
		},
		{
			name: "boundary_values",
			regions: region.Regions{
				region.Astana,
				region.Ulytau,
			}, // first and last valid regions
		},
		{
			name: "all_valid_regions",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
				region.Shymkent,
				region.Abai,
				region.Akmola,
				region.Aktobe,
				region.AlmatyRegion,
				region.Atyrau,
				region.EastKazakhstan,
				region.Zhambyl,
				region.Jetisu,
				region.WestKazakhstan,
				region.Karaganda,
				region.Kostanay,
				region.Kyzylorda,
				region.Mangystau,
				region.Pavlodar,
				region.NorthKazakhstan,
				region.Turkestan,
				region.Ulytau,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// Test validation indirectly through UpdateUserRegions with admin context
			mc := minimock.NewController(t)
			repoMock := mocks.NewRepositoryMock(mc)

			if tt.expectedError == "" {
				repoMock.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").
					Return(auth.User{
						ID:       1,
						Username: "testuser",
					}, nil)
				repoMock.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(1), tt.regions).
					Return(nil)
			}

			service := authservice.NewAuthService(
				db.New(newRepositoryDB(repoMock)),
				"test-secret",
				nil,
			)
			ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
				Username: "admin",
				Roles:    auth.UserRoles{auth.UserRoleAdmin},
			})

			_, err := service.UpdateUserRegions(ctx, "testuser", tt.regions)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
