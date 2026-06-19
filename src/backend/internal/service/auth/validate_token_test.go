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

func TestService_ValidateToken(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx         context.Context
		tokenString string
	}

	tests := []struct {
		name      string
		args      args
		prepare   func(mc *minimock.Controller) (*mocks.RepositoryMock, string)
		wantValid bool
		wantUser  authmodel.User
		wantExp   int64
		wantErr   assert.ErrorAssertionFunc
	}{
		{
			name: "valid token with all claims",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				user := authmodel.User{
					Username: "testuser",
					Regions:  region.Regions{region.Astana, region.Almaty},
					Name:     "Test User",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}
				validToken := generateTestToken("test-secret", user, time.Now().Add(time.Hour))

				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").Return(user, nil)

				return repo, validToken
			},
			wantValid: true,
			wantUser: authmodel.User{
				Username: "testuser",
				Regions:  region.Regions{region.Astana, region.Almaty},
				Name:     "Test User",
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "valid token with minimal claims (no regions, no name, no roles)",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte("test-secret"))

				user := authmodel.User{
					Username: "testuser",
				}
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").Return(user, nil)

				return repo, tokenString
			},
			wantValid: true,
			wantUser: authmodel.User{
				Username: "testuser",
				Regions:  region.Regions{},
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "valid token with no roles defaults to user role",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
					"regions":  []interface{}{float64(1), float64(2)},
					"name":     "Test User",
				})
				tokenString, _ := token.SignedString([]byte("test-secret"))

				user := authmodel.User{
					Username: "testuser",
					Regions:  region.Regions{region.Astana, region.Almaty},
					Name:     "Test User",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").Return(user, nil)

				return repo, tokenString
			},
			wantValid: true,
			wantUser: authmodel.User{
				Username: "testuser",
				Regions:  region.Regions{region.Astana, region.Almaty},
				Name:     "Test User",
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "invalid token format",
			args: args{
				ctx:         t.Context(),
				tokenString: "invalid.token.format",
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				return repo, "invalid.token.format"
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "expired token",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				user := authmodel.User{
					Username: "testuser",
					Regions:  region.Regions{region.Astana, region.Almaty},
					Name:     "Test User",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}
				expiredToken := generateTestToken("test-secret", user, time.Now().Add(-time.Hour))
				return repo, expiredToken
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with wrong secret",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				user := authmodel.User{
					Username: "testuser",
					Regions:  region.Regions{region.Astana, region.Almaty},
					Name:     "Test User",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}
				wrongSecretToken := generateTestToken(
					"wrong-secret",
					user,
					time.Now().Add(time.Hour),
				)
				return repo, wrongSecretToken
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token without username",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"exp": jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte("test-secret"))
				return repo, tokenString
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token without expiration",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
				})
				tokenString, _ := token.SignedString([]byte("test-secret"))
				return repo, tokenString
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)

			repo, tokenString := tt.prepare(mc)
			if tt.args.tokenString != "" {
				tokenString = tt.args.tokenString
			}

			service := auth.NewAuthService(db.New(newRepositoryDB(repo)), "test-secret", nil)
			gotValid, gotUser, gotExp, err := service.ValidateToken(tt.args.ctx, tokenString)

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantValid, gotValid)
			assert.Equal(t, tt.wantUser, gotUser)
			if !tt.wantValid || err != nil {
				assert.Equal(t, tt.wantExp, gotExp)
			} else {
				assert.Positive(t, gotExp)
			}
		})
	}
}

func generateTestToken(secretKey string, user authmodel.User, expiration time.Time) string {
	roleIDs := make([]int32, len(user.Roles))
	for i, role := range user.Roles {
		roleIDs[i] = int32(role)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": user.Username,
		"exp":      jwt.NewNumericDate(expiration),
		"regions":  user.Regions,
		"name":     user.Name,
		"roles":    roleIDs,
	})
	tokenString, _ := token.SignedString([]byte(secretKey))
	return tokenString
}
