package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_SetUserRegions(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx      context.Context
		username string
		regions  region.Regions
	}

	tests := []struct {
		name        string
		args        args
		prepare     func(mc *minimock.Controller) *mocks.RepositoryMock
		wantRegions region.Regions
		wantErr     assert.ErrorAssertionFunc
	}{
		{
			// Admin user successfully assigns multiple regions to target user
			name: "successful region assignment by admin",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				regions:  region.Regions{region.Astana, region.Almaty},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				targetUser := authmodel.User{ID: 5, Username: "targetuser"}
				expectedRegions := region.Regions{region.Astana, region.Almaty}

				repo := mocks.NewRepositoryMock(mc)
				// Expect to fetch the target user first
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "targetuser").
					Return(targetUser, nil)
				// Then update their regions
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, targetUser.ID,
					expectedRegions).Return(nil)
				return repo
			},
			wantRegions: region.Regions{region.Astana, region.Almaty},
			wantErr:     assert.NoError,
		},
		{
			name: "failed region assignment without admin context",
			args: args{
				ctx:      t.Context(),
				username: "targetuser",
				regions:  region.Regions{region.Astana},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRegions: nil,
			wantErr:     assert.Error,
		},
		{
			name: "failed region assignment by non-admin user",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "regularuser",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				regions:  region.Regions{region.Astana},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRegions: nil,
			wantErr:     assert.Error,
		},
		{
			name: "failed region assignment with empty username",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "",
				regions:  region.Regions{region.Astana},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRegions: nil,
			wantErr:     assert.Error,
		},
		{
			name: "successful region assignment with empty regions",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				regions:  region.Regions{},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "targetuser").
					Return(authmodel.User{ID: 5, Username: "targetuser"}, nil)
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(5), region.Regions{}).
					Return(nil)
				return repo
			},
			wantRegions: region.Regions{},
			wantErr:     assert.NoError,
		},
		{
			name: "failed region assignment with out-of-range region (negative)",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				regions:  region.Regions{-1},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRegions: nil,
			wantErr:     assert.Error,
		},
		{
			name: "failed region assignment with out-of-range region (too large)",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				regions:  region.Regions{21},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRegions: nil,
			wantErr:     assert.Error,
		},
		{
			name: "failed region assignment with duplicate regions",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				regions:  region.Regions{region.Astana, region.Astana},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRegions: nil,
			wantErr:     assert.Error,
		},
		{
			name: "failed region assignment when user not found",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "nonexistent",
				regions:  region.Regions{region.Astana},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "nonexistent").
					Return(authmodel.User{}, errors.New("user not found"))
				return repo
			},
			wantRegions: nil,
			wantErr:     assert.Error,
		},
		{
			name: "failed region assignment when repository update fails",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				regions:  region.Regions{region.Astana, region.Almaty},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "targetuser").
					Return(authmodel.User{ID: 5, Username: "targetuser"}, nil)
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(5),
					region.Regions{region.Astana, region.Almaty}).
					Return(errors.New("database error"))
				return repo
			},
			wantRegions: nil,
			wantErr:     assert.Error,
		},
		{
			name: "successful region assignment with all regions (0-20)",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				regions: region.Regions{
					0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
					11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "targetuser").
					Return(authmodel.User{ID: 5, Username: "targetuser"}, nil)
				repo.UpdateUserRegionsMock.Expect(minimock.AnyContext, int32(5),
					region.Regions{
						0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
						11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
					}).
					Return(nil)
				return repo
			},
			wantRegions: region.Regions{
				0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
				11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			service := auth.NewAuthService(db.New(newRepositoryDB(repo)), "test-secret", nil)

			gotRegions, err := service.SetUserRegions(
				tt.args.ctx,
				tt.args.username,
				tt.args.regions,
			)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantRegions, gotRegions)
		})
	}
}
