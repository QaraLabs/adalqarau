package auth_test

import (
	"context"
	"errors"
	"testing"

	auth2 "github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/service/auth"
	"github.com/DACA-Project/daca-api/internal/service/auth/mocks"
	"github.com/DACA-Project/daca-api/internal/tools/password"
	"github.com/gojuno/minimock/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_Login(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx  context.Context
		user auth2.User
	}

	tests := []struct {
		name     string
		args     args
		prepare  func(mc *minimock.Controller) *mocks.RepositoryMock
		want     auth2.Token
		wantUser auth2.User
		wantErr  assert.ErrorAssertionFunc
	}{
		{
			name: "successful login with valid credentials",
			args: args{
				ctx: t.Context(),
				user: auth2.User{
					Username: "testuser",
					Password: "password123",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				expectedPasswordHash := getTestPasswordHash("password123", "test-secret")
				expectedUser := auth2.User{
					ID:       1,
					Username: "testuser",
					Regions:  []int32{1, 2},
					Name:     "Test User",
					Roles:    auth2.UserRoles{auth2.UserRoleUser},
				}
				repo.GetUserMock.Expect(t.Context(), "testuser", expectedPasswordHash).
					Return(expectedUser, nil)
				return repo
			},
			want: auth2.Token{
				ExpiresIn: 604800,
			},
			wantUser: auth2.User{
				ID:       1,
				Username: "testuser",
				Regions:  []int32{1, 2},
				Name:     "Test User",
				Roles:    auth2.UserRoles{auth2.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "failed login with invalid credentials",
			args: args{
				ctx: t.Context(),
				user: auth2.User{
					Username: "testuser",
					Password: "wrongpassword",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				expectedPasswordHash := getTestPasswordHash("wrongpassword", "test-secret")
				repo.GetUserMock.Expect(t.Context(), "testuser", expectedPasswordHash).
					Return(auth2.User{}, errors.New("user not found"))
				return repo
			},
			want:     auth2.Token{},
			wantUser: auth2.User{},
			wantErr:  assert.Error,
		},
		{
			name: "failed login with empty password",
			args: args{
				ctx: t.Context(),
				user: auth2.User{
					Username: "testuser",
					Password: "",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				return repo
			},
			want:     auth2.Token{},
			wantUser: auth2.User{},
			wantErr:  assert.Error,
		},
		{
			name: "successful login with admin role",
			args: args{
				ctx: t.Context(),
				user: auth2.User{
					Username: "admin",
					Password: "adminpass",
				},
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				expectedPasswordHash := getTestPasswordHash("adminpass", "test-secret")
				expectedUser := auth2.User{
					ID:       2,
					Username: "admin",
					Regions:  []int32{1, 2, 3},
					Name:     "Admin User",
					Roles:    auth2.UserRoles{auth2.UserRoleAdmin},
				}
				repo.GetUserMock.Expect(t.Context(), "admin", expectedPasswordHash).
					Return(expectedUser, nil)
				return repo
			},
			want: auth2.Token{
				ExpiresIn: 604800,
			},
			wantUser: auth2.User{
				ID:       2,
				Username: "admin",
				Regions:  []int32{1, 2, 3},
				Name:     "Admin User",
				Roles:    auth2.UserRoles{auth2.UserRoleAdmin},
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)

			repo := tt.prepare(mc)
			service := auth.NewAuthService(repo, "test-secret")

			gotToken, gotUser, err := service.Login(tt.args.ctx, tt.args.user)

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

func getTestPasswordHash(pwd, secretKey string) string {
	hash, err := password.HashPassword(pwd, secretKey)
	if err != nil {
		panic(err) // This should never happen in tests with valid inputs
	}
	return hash
}

func validateGeneratedToken(t *testing.T, tokenString, secretKey string, expectedUser auth2.User) {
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
		assert.Equal(t, expectedUser.Regions, regions)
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
