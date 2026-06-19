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
	"github.com/stretchr/testify/require"
)

func TestService_Register(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx  context.Context
		user authmodel.User
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) *mocks.RepositoryMock
		want    authmodel.Token
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "successful registration with admin context",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newuser",
					Password: "password1234",
					Name:     "New User",
					Regions:  region.Regions{region.Astana, region.Almaty},
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.UserExistsMock.Expect(minimock.AnyContext, "newuser").Return(false, nil)
				repo.CreateUserMock.Set(
					func(_ context.Context, _ authmodel.User) error { return nil },
				)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "newuser").Return(
					authmodel.User{
						ID:       101,
						Username: "newuser",
						Name:     "New User",
						Regions:  region.Regions{region.Astana, region.Almaty},
						Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
					},
					nil,
				)
				return repo
			},
			want: authmodel.Token{
				ExpiresIn: 3600,
			},
			wantErr: assert.NoError,
		},
		{
			name: "failed registration without admin context",
			args: args{
				ctx: t.Context(),
				user: authmodel.User{
					Username: "newuser",
					Password: "password1234",
					Name:     "New User",
					Regions:  region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "failed registration with non-admin context",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "user",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newuser",
					Password: "password1234",
					Name:     "New User",
					Regions:  region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "failed registration with empty username",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "",
					Password: "password1234",
					Name:     "New User",
					Regions:  region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "failed registration with empty password",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newuser",
					Password: "",
					Name:     "New User",
					Regions:  region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "failed registration with empty regions",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newuser",
					Password: "password1234",
					Name:     "New User",
					Regions:  region.Regions{},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "failed registration with empty name",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newuser",
					Password: "password1234",
					Name:     "",
					Regions:  region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "failed registration when user already exists",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "existinguser",
					Password: "password1234",
					Name:     "Existing User",
					Regions:  region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.UserExistsMock.Expect(minimock.AnyContext, "existinguser").Return(true, nil)
				return repo
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "failed registration when checking user existence fails",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newuser",
					Password: "password1234",
					Name:     "New User",
					Regions:  region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.UserExistsMock.Expect(minimock.AnyContext, "newuser").
					Return(false, errors.New("database error"))
				return repo
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "failed registration when creating user fails",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newuser",
					Password: "password1234",
					Name:     "New User",
					Regions:  region.Regions{region.Astana},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.UserExistsMock.Expect(minimock.AnyContext, "newuser").Return(false, nil)
				repo.CreateUserMock.Set(func(_ context.Context, _ authmodel.User) error {
					return errors.New("database error")
				})
				return repo
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
		{
			name: "successful registration with default user role when roles not specified",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "admin",
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newuser",
					Password: "password1234",
					Name:     "New User",
					Regions:  region.Regions{region.Astana},
					Roles:    authmodel.UserRoles{}, // Empty roles
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.UserExistsMock.Expect(minimock.AnyContext, "newuser").Return(false, nil)
				repo.CreateUserMock.Set(
					func(_ context.Context, _ authmodel.User) error { return nil },
				)
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "newuser").Return(
					authmodel.User{
						ID:       102,
						Username: "newuser",
						Name:     "New User",
						Regions:  region.Regions{region.Astana},
						Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
					},
					nil,
				)
				return repo
			},
			want: authmodel.Token{
				ExpiresIn: 3600,
			},
			wantErr: assert.NoError,
		},
		{
			name: "failed registration when non-admin tries to assign admin role",
			args: args{
				ctx: context_info.SetContextInfo(t.Context(), context_info.ContextInfo{
					Username: "regularuser",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
					Regions:  region.Regions{region.Astana},
				}),
				user: authmodel.User{
					Username: "newadmin",
					Password: "password1234",
					Name:     "New Admin",
					Regions:  region.Regions{region.Astana},
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			want:    authmodel.Token{},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			service := auth.NewAuthService(db.New(newRepositoryDB(repo)), "test-secret", nil)

			gotToken, err := service.Register(tt.args.ctx, tt.args.user)

			tt.wantErr(t, err)
			if err != nil {
				assert.Equal(t, tt.want, gotToken)
				return
			}

			assert.Equal(t, tt.want.ExpiresIn, gotToken.ExpiresIn)
			assert.NotEmpty(t, gotToken.AccessToken)
			require.NotEmpty(t, gotToken.RefreshToken)
		})
	}
}
