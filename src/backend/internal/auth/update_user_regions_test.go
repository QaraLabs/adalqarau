package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/authctx"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// initialRegions differ from every requested set, so a skipped or partial
// update cannot pass as a successful one.
var initialRegions = region.Regions{region.Karaganda}

func assertStoredRegions(t *testing.T, repo *fakeRepository, want region.Regions) {
	t.Helper()
	stored, found := repo.user("testuser")
	require.True(t, found)
	assert.Equal(t, want, stored.Regions)
}

func TestService_UpdateUserRegions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		username       string
		regions        region.Regions
		failLookup     error
		failWrite      error
		setupContext   func() context.Context
		expectedError  string
		expectedReason apperror.Reason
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
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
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
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "user",
					Roles:    auth.UserRoles{auth.UserRoleUser},
				})
			},
			expectedReason: apperror.ReasonAdminRightsRequired,
		},
		{
			name:     "error_non_admin_self_update_regions",
			username: "viewer@example.com",
			regions: region.Regions{
				region.Astana,
				region.Almaty,
			},
			setupContext: func() context.Context {
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "viewer@example.com",
					Roles:    auth.UserRoles{auth.UserRoleViewer},
				})
			},
			expectedReason: apperror.ReasonAdminRightsRequired,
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
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			expectedReason: apperror.ReasonUsernameRequired,
		},
		{
			name:     "error_invalid_regions_out_of_range",
			username: "testuser",
			regions:  region.Regions{region.Region(999)}, // invalid region
			setupContext: func() context.Context {
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			expectedReason: apperror.ReasonInvalidUserRegions,
		},
		{
			name:     "success_update_unspecified_region",
			username: "testuser",
			regions:  region.Regions{region.Unspecified},
			setupContext: func() context.Context {
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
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
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			expectedReason: apperror.ReasonInvalidUserRegions,
		},
		{
			// An empty list opens every region, so it must be chosen explicitly.
			name:     "error_empty_regions",
			username: "testuser",
			regions:  region.Regions{},
			setupContext: func() context.Context {
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			expectedReason: apperror.ReasonUserRegionsRequired,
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
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			expectedReason: apperror.ReasonUserNotFound,
		},
		{
			name:     "error_lookup_fails",
			username: "testuser",
			regions:  region.Regions{region.Astana},
			setupContext: func() context.Context {
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			failLookup:    errors.New("user not found"),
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
				return authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
					Username: "admin",
					Roles:    auth.UserRoles{auth.UserRoleAdmin},
				})
			},
			failWrite:     errors.New("database error"),
			expectedError: "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := newFakeRepository(auth.User{ID: 1, Username: "testuser", Regions: initialRegions})
			repo.failLookup, repo.failWrite = tt.failLookup, tt.failWrite

			service := newAuthService(t, repo)
			ctx := tt.setupContext()

			result, err := service.UpdateUserRegions(ctx, tt.username, tt.regions)

			if tt.expectedError != "" || tt.expectedReason != "" {
				require.Error(t, err)
				assertFailure(t, err, tt.expectedReason, tt.expectedError)
				assert.Nil(t, result)
				assertStoredRegions(t, repo, initialRegions)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedResult, result)
				assertStoredRegions(t, repo, tt.expectedResult)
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
			repo := newFakeRepository(auth.User{ID: 1, Username: "testuser", Regions: initialRegions})

			service := newAuthService(t, repo)
			ctx := authctx.SetContextInfo(t.Context(), authctx.ContextInfo{
				Username: "admin",
				Roles:    auth.UserRoles{auth.UserRoleAdmin},
			})

			_, err := service.UpdateUserRegions(ctx, "testuser", tt.regions)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assertStoredRegions(t, repo, initialRegions)
			} else {
				require.NoError(t, err)
				assertStoredRegions(t, repo, tt.regions)
			}
		})
	}
}
