package auth_test

import (
	"context"
	"testing"

	authmodel "github.com/DACA-Project/daca/src/backend/internal/model/auth"
	"github.com/DACA-Project/daca/src/backend/internal/model/region"
	"github.com/DACA-Project/daca/src/backend/internal/service/auth"
	"github.com/DACA-Project/daca/src/backend/internal/service/auth/mocks"
	"github.com/DACA-Project/daca/src/backend/internal/tools/password"
	"github.com/gojuno/minimock/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_Login(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx        context.Context
		user       authmodel.User
		rememberMe bool
	}

	tests := []struct {
		name     string
		args     args
		prepare  func(mc *minimock.Controller) *mocks.RepositoryMock
		want     authmodel.Token
		wantUser authmodel.User
		wantErr  assert.ErrorAssertionFunc
	}{
		{
			name: "successful login with valid credentials",
			args: args{
				ctx: t.Context(),
				user: authmodel.User{
					Username: "testuser",
					Password: "password123",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				// Stored bcrypt hash for provided password
				bcryptHash, _ := password.HashPasswordBcrypt("password123")
				expectedUser := authmodel.User{
					ID:       1,
					Username: "testuser",
					Password: bcryptHash,
					Regions:  region.Regions{region.Astana, region.Almaty},
					Name:     "Test User",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}
				repo.GetUserByUsernameMock.When(t.Context(), "testuser").Then(expectedUser, nil)
				return repo
			},
			want: authmodel.Token{
				ExpiresIn: 3600,
			},
			wantUser: authmodel.User{
				ID:       1,
				Username: "testuser",
				Regions:  region.Regions{region.Astana, region.Almaty},
				Name:     "Test User",
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "failed login with invalid credentials",
			args: args{
				ctx: t.Context(),
				user: authmodel.User{
					Username: "testuser",
					Password: "wrongpassword",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				// DB has bcrypt hash for the real password, but provided is wrong
				bcryptHash, _ := password.HashPasswordBcrypt("password123")
				expectedUser := authmodel.User{ID: 1, Username: "testuser", Password: bcryptHash}
				repo.GetUserByUsernameMock.When(t.Context(), "testuser").Then(expectedUser, nil)
				return repo
			},
			want:     authmodel.Token{},
			wantUser: authmodel.User{},
			wantErr:  assert.Error,
		},
		{
			name: "failed login with empty password",
			args: args{
				ctx: t.Context(),
				user: authmodel.User{
					Username: "testuser",
					Password: "",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				// Return any user with a stored hash; empty password should fail verification
				bcryptHash, _ := password.HashPasswordBcrypt("some-pass")
				u := authmodel.User{ID: 1, Username: "testuser", Password: bcryptHash}
				repo.GetUserByUsernameMock.When(t.Context(), "testuser").Then(u, nil)
				return repo
			},
			want:     authmodel.Token{},
			wantUser: authmodel.User{},
			wantErr:  assert.Error,
		},
		{
			name: "successful login with admin role",
			args: args{
				ctx: t.Context(),
				user: authmodel.User{
					Username: "admin",
					Password: "adminpass",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				bcryptHash, _ := password.HashPasswordBcrypt("adminpass")
				expectedUser := authmodel.User{
					ID:       2,
					Username: "admin",
					Password: bcryptHash,
					Regions: region.Regions{
						region.Astana,
						region.Almaty,
						region.Shymkent,
					},
					Name:  "Admin User",
					Roles: authmodel.UserRoles{authmodel.UserRoleAdmin},
				}
				repo.GetUserByUsernameMock.When(t.Context(), "admin").Then(expectedUser, nil)
				return repo
			},
			want: authmodel.Token{
				ExpiresIn: 3600,
			},
			wantUser: authmodel.User{
				ID:       2,
				Username: "admin",
				Regions: region.Regions{
					region.Astana,
					region.Almaty,
					region.Shymkent,
				},
				Name:  "Admin User",
				Roles: authmodel.UserRoles{authmodel.UserRoleAdmin},
			},
			wantErr: assert.NoError,
		},
		{
			name: "successful login with remember me enabled",
			args: args{
				ctx: t.Context(),
				user: authmodel.User{
					Username: "testuser",
					Password: "password123",
				},
				rememberMe: true,
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				bcryptHash, _ := password.HashPasswordBcrypt("password123")
				expectedUser := authmodel.User{
					ID:       1,
					Username: "testuser",
					Password: bcryptHash,
					Regions:  region.Regions{region.Astana, region.Almaty},
					Name:     "Test User",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}
				repo.GetUserByUsernameMock.When(t.Context(), "testuser").Then(expectedUser, nil)
				return repo
			},
			want: authmodel.Token{
				ExpiresIn: 604800, // 1 week in seconds
			},
			wantUser: authmodel.User{
				ID:       1,
				Username: "testuser",
				Regions:  region.Regions{region.Astana, region.Almaty},
				Name:     "Test User",
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)

			repo := tt.prepare(mc)
			service := auth.NewAuthService(repo, "test-secret", nil)

			gotToken, gotUser, err := service.Login(tt.args.ctx, tt.args.user, tt.args.rememberMe)

			tt.wantErr(t, err)
			if err != nil {
				assert.Equal(t, tt.want, gotToken)
				assert.Equal(t, tt.wantUser, gotUser)
				return
			}

			assert.Equal(t, tt.want.ExpiresIn, gotToken.ExpiresIn)
			assert.NotEmpty(t, gotToken.AccessToken)
			assert.NotEmpty(t, gotToken.RefreshToken)
			assert.Equal(t, tt.wantUser, gotUser)

			validateGeneratedToken(t, gotToken.AccessToken, "test-secret", tt.wantUser)
			validateGeneratedToken(t, gotToken.RefreshToken, "test-secret", tt.wantUser)
		})
	}
}

func validateGeneratedToken(
	t *testing.T,
	tokenString, secretKey string,
	expectedUser authmodel.User,
) {
	token, err := jwt.Parse(tokenString, func(_ *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})
	require.NoError(t, err)
	require.True(t, token.Valid)

	claims, ok := token.Claims.(jwt.MapClaims)
	require.True(t, ok)

	assert.Equal(t, expectedUser.Username, claims["username"])
	assert.Equal(t, expectedUser.Name, claims["name"])

	if len(expectedUser.Regions) > 0 {
		regionsInterface := claims["regions"].([]interface{})
		regions := make([]int32, len(regionsInterface))
		for i, r := range regionsInterface {
			regions[i] = int32(r.(float64))
		}
		assert.Equal(t, expectedUser.Regions.ToInt32s(), regions)
	}

	if len(expectedUser.Roles) > 0 {
		rolesInterface := claims["roles"].([]interface{})
		roles := make([]int32, len(rolesInterface))
		for i, r := range rolesInterface {
			roles[i] = int32(r.(float64))
		}
		expectedRoleIDs := make([]int32, len(expectedUser.Roles))
		for i, role := range expectedUser.Roles {
			expectedRoleIDs[i] = int32(role)
		}
		assert.Equal(t, expectedRoleIDs, roles)
	}
}
