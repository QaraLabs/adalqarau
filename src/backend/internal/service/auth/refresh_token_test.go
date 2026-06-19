package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"

	authmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/auth/mocks"
	"github.com/gojuno/minimock/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestService_RefreshToken(t *testing.T) {
	t.Parallel()

	secretKey := "test-secret"

	// Helper to generate a valid refresh token
	generateValidToken := func(user authmodel.User, expiresIn time.Duration) string {
		roleIDs := make([]int32, len(user.Roles))
		for i, role := range user.Roles {
			roleIDs[i] = int32(role)
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"username": user.Username,
			"exp":      jwt.NewNumericDate(time.Now().Add(expiresIn)),
			"regions":  user.Regions,
			"name":     user.Name,
			"roles":    roleIDs,
		})
		tokenString, _ := token.SignedString([]byte(secretKey))
		return tokenString
	}

	type args struct {
		ctx             context.Context
		oldRefreshToken string
	}

	tests := []struct {
		name     string
		args     args
		prepare  func(mc *minimock.Controller) *mocks.RepositoryMock
		wantUser authmodel.User
		wantErr  assert.ErrorAssertionFunc
	}{
		{
			name: "successful token refresh with valid refresh token",
			args: args{
				ctx: t.Context(),
				oldRefreshToken: generateValidToken(authmodel.User{
					ID:       1,
					Username: "testuser",
					Name:     "Test User",
					Regions:  region.Regions{region.Astana, region.Almaty},
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}, 24*time.Hour),
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.When(t.Context(), "testuser").Then(authmodel.User{
					ID:       1,
					Username: "testuser",
					Name:     "Test User",
					Regions:  region.Regions{region.Astana, region.Almaty},
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}, nil)
				return repo
			},
			wantUser: authmodel.User{
				ID:       1,
				Username: "testuser",
				Name:     "Test User",
				Regions:  region.Regions{region.Astana, region.Almaty},
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "failed token refresh with expired token",
			args: args{
				ctx: t.Context(),
				oldRefreshToken: generateValidToken(authmodel.User{
					ID:       1,
					Username: "testuser",
					Name:     "Test User",
					Regions:  region.Regions{region.Astana},
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}, -1*time.Hour), // Expired token
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantUser: authmodel.User{},
			wantErr:  assert.Error,
		},
		{
			name: "failed token refresh with invalid token",
			args: args{
				ctx:             t.Context(),
				oldRefreshToken: "invalid-token-string",
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantUser: authmodel.User{},
			wantErr:  assert.Error,
		},
		{
			name: "failed token refresh with empty token",
			args: args{
				ctx:             t.Context(),
				oldRefreshToken: "",
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				return mocks.NewRepositoryMock(mc)
			},
			wantUser: authmodel.User{},
			wantErr:  assert.Error,
		},
		{
			name: "successful token refresh with admin user",
			args: args{
				ctx: t.Context(),
				oldRefreshToken: generateValidToken(authmodel.User{
					ID:       2,
					Username: "admin",
					Name:     "Admin User",
					Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
				}, 24*time.Hour),
			},
			prepare: func(mc *minimock.Controller) *mocks.RepositoryMock {
				repo := mocks.NewRepositoryMock(mc)
				repo.GetUserByUsernameMock.When(t.Context(), "admin").Then(authmodel.User{
					ID:       2,
					Username: "admin",
					Name:     "Admin User",
					Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
					Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
				}, nil)
				return repo
			},
			wantUser: authmodel.User{
				ID:       2,
				Username: "admin",
				Name:     "Admin User",
				Regions:  region.Regions{region.Astana, region.Almaty, region.Shymkent},
				Roles:    authmodel.UserRoles{authmodel.UserRoleAdmin},
			},
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo := tt.prepare(mc)
			service := auth.NewAuthService(db.New(newRepositoryDB(repo)), secretKey, nil)

			gotToken, gotUser, err := service.RefreshToken(tt.args.ctx, tt.args.oldRefreshToken)

			tt.wantErr(t, err)
			if err != nil {
				assert.Equal(t, authmodel.Token{}, gotToken)
				assert.Equal(t, tt.wantUser, gotUser)
				return
			}

			assert.Equal(t, int64(3600), gotToken.ExpiresIn)
			assert.NotEmpty(t, gotToken.AccessToken)
			assert.NotEmpty(t, gotToken.RefreshToken)
			assert.Equal(t, tt.wantUser, gotUser)

			// Validate the new tokens
			validateGeneratedToken(t, gotToken.AccessToken, secretKey, tt.wantUser)
			validateGeneratedToken(t, gotToken.RefreshToken, secretKey, tt.wantUser)
		})
	}
}
