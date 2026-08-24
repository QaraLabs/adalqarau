package auth_test

import (
	"context"
	"errors"
	"testing"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth/mocks"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
)

func TestService_SetUserRoles(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx      context.Context
		username string
		roles    authmodel.UserRoles
	}

	tests := []struct {
		name      string
		args      args
		prepare   func(mc *minimock.Controller) *mocks.RepositoryMock
		wantRoles authmodel.UserRoles
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name: "successful role assignment by admin",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "targetuser").
					Return(authmodel.User{ID: 5, Username: "targetuser"}, nil)
				repo.SetUserRolesMock.Expect(minimock.AnyContext, int32(5), authmodel.UserRoles{authmodel.UserRoleUser}).
					Return(nil)
				return repo
			},
			wantRoles: authmodel.UserRoles{authmodel.UserRoleUser},
			wantErr:   assert.NoError,
		},
		{
			name: "failed role assignment without admin context",
			args: args{
				ctx:      t.Context(),
				username: "targetuser",
				roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRoles: nil,
			wantErr:   assert.Error,
		},
		{
			name: "failed role assignment by non-admin user",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "regularuser",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRoles: nil,
			wantErr:   assert.Error,
		},
		{
			name: "failed role assignment with empty username",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "",
				roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantRoles: nil,
			wantErr:   assert.Error,
		},
		{
			name: "successful role assignment with default user role when roles empty",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				roles:    authmodel.UserRoles{},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "targetuser").
					Return(authmodel.User{ID: 5, Username: "targetuser"}, nil)
				repo.SetUserRolesMock.Expect(minimock.AnyContext, int32(5), authmodel.UserRoles{authmodel.UserRoleUser}).
					Return(nil)
				return repo
			},
			wantRoles: authmodel.UserRoles{authmodel.UserRoleUser},
			wantErr:   assert.NoError,
		},
		{
			name: "failed role assignment when user not found",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "nonexistent",
				roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "nonexistent").
					Return(authmodel.User{}, errors.New("user not found"))
				return repo
			},
			wantRoles: nil,
			wantErr:   assert.Error,
		},
		{
			name: "failed role assignment when repository fails",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "targetuser").
					Return(authmodel.User{ID: 5, Username: "targetuser"}, nil)
				repo.SetUserRolesMock.Expect(minimock.AnyContext, int32(5), authmodel.UserRoles{authmodel.UserRoleUser}).
					Return(errors.New("database error"))
				return repo
			},
			wantRoles: nil,
			wantErr:   assert.Error,
		},
		{
			name: "successful assignment of admin role by admin",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "targetuser").
					Return(authmodel.User{ID: 5, Username: "targetuser"}, nil)
				repo.SetUserRolesMock.Expect(minimock.AnyContext, int32(5), authmodel.UserRoles{authmodel.UserRoleAdmin}).
					Return(nil)
				return repo
			},
			wantRoles: authmodel.UserRoles{authmodel.UserRoleAdmin},
			wantErr:   assert.NoError,
		},
		{
			// Admin assigns both user and admin roles to target user
			name: "successful assignment of multiple roles",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				username: "targetuser",
				roles:    authmodel.UserRoles{authmodel.UserRoleUser, authmodel.UserRoleAdmin},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				const (
					targetUserID   = int32(5)
					targetUsername = "targetuser"
				)
				newRoles := authmodel.UserRoles{authmodel.UserRoleUser, authmodel.UserRoleAdmin}

				m := mocks.NewRepositoryMock(mc)
				// First, retrieve the target user by username
				m.GetUserByUsernameMock.Expect(minimock.AnyContext, targetUsername).
					Return(authmodel.User{ID: targetUserID, Username: targetUsername}, nil)
				// Then, set the new roles for the user
				m.SetUserRolesMock.Expect(minimock.AnyContext, targetUserID, newRoles).
					Return(nil)
				return m
			},
			wantRoles: authmodel.UserRoles{authmodel.UserRoleUser, authmodel.UserRoleAdmin},
			wantErr:   assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			service := auth.NewAuthService(repo)

			gotRoles, err := service.SetUserRoles(tt.args.ctx, tt.args.username, tt.args.roles)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantRoles, gotRoles)
		})
	}
}

func TestService_SetUserRolesAllowsSelfManagement(t *testing.T) {
	t.Parallel()

	const adminEmail = "roman.vassilchenko.work@gmail.com"
	tests := []struct {
		name        string
		roles       authmodel.UserRoles
		adminEmail  string
		googleEmail string
	}{
		{
			name:  "admin can change own roles",
			roles: authmodel.UserRoles{authmodel.UserRoleAdmin},
		},
		{
			name:        "configured account can assign own admin role",
			roles:       authmodel.UserRoles{authmodel.UserRoleViewer},
			adminEmail:  adminEmail,
			googleEmail: "Roman.Vassilchenko.Work@GMAIL.COM",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			const userID = int32(7)
			mc := minimock.NewController(t)
			repo := mocks.NewRepositoryMock(mc)
			repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "self").Return(authmodel.User{
				ID: userID, Username: "self", GoogleEmail: tt.googleEmail,
			}, nil)
			repo.SetUserRolesMock.Expect(
				minimock.AnyContext,
				userID,
				authmodel.UserRoles{authmodel.UserRoleAdmin},
			).Return(nil)
			service := auth.NewAuthService(repo, tt.adminEmail)
			ctx := context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
				UserID: userID, Username: "self", Roles: tt.roles,
			})

			got, err := service.SetUserRoles(
				ctx,
				"self",
				authmodel.UserRoles{authmodel.UserRoleAdmin},
			)

			assert.NoError(t, err)
			assert.Equal(t, authmodel.UserRoles{authmodel.UserRoleAdmin}, got)
		})
	}
}
