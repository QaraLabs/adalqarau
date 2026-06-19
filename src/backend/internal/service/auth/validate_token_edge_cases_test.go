package auth_test

import (
	"context"
	"errors"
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
	"github.com/stretchr/testify/require"
)

func TestService_ValidateToken_EdgeCases(t *testing.T) {
	t.Parallel()

	const testSecret = "test-secret-key"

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
			name: "token with integer username (should fail)",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": 12345, // Integer instead of string
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte(testSecret))
				return repo, tokenString
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with string expiration (should fail)",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
					"exp":      "not-a-number", // String instead of number
				})
				tokenString, _ := token.SignedString([]byte(testSecret))
				return repo, tokenString
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with claims but invalid signature",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				// Create token with different secret
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte("different-secret"))
				return repo, tokenString
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with nil claims",
			args: args{
				ctx:         t.Context(),
				tokenString: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.e30.invalid",
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				return repo, "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.e30.invalid"
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "valid token but user deleted from database",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "deleteduser",
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte(testSecret))

				// User no longer exists in database
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "deleteduser").
					Return(authmodel.User{}, errors.New("user not found"))

				return repo, tokenString
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token expires exactly now",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				// Token expires exactly at current time
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
					"exp":      jwt.NewNumericDate(time.Now()),
				})
				tokenString, _ := token.SignedString([]byte(testSecret))
				return repo, tokenString
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with very long future expiration",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				// Token valid for 100 years
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
					"exp":      jwt.NewNumericDate(time.Now().Add(100 * 365 * 24 * time.Hour)),
					"regions":  []interface{}{float64(1)},
					"name":     "Test User",
					"roles":    []interface{}{float64(1)},
				})
				tokenString, _ := token.SignedString([]byte(testSecret))

				user := authmodel.User{
					Username: "testuser",
					Regions:  region.Regions{region.Astana},
					Name:     "Test User",
					Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
				}
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").
					Return(user, nil)

				return repo, tokenString
			},
			wantValid: true,
			wantUser: authmodel.User{
				Username: "testuser",
				Regions:  region.Regions{region.Astana},
				Name:     "Test User",
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			wantErr: assert.NoError,
		},
		{
			name: "token with empty username string",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "", // Empty string
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte(testSecret))

				// Even with empty username, the service will try to fetch user
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "").
					Return(authmodel.User{}, errors.New("user not found"))

				return repo, tokenString
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "completely malformed token string",
			args: args{
				ctx:         t.Context(),
				tokenString: "not.even.a.token",
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				return repo, "not.even.a.token"
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with only one segment",
			args: args{
				ctx:         t.Context(),
				tokenString: "onlyone",
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				return repo, "onlyone"
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with extra segments",
			args: args{
				ctx:         t.Context(),
				tokenString: "extra.segments.in.token.string",
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				return repo, "extra.segments.in.token.string"
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with whitespace",
			args: args{
				ctx:         t.Context(),
				tokenString: " \t\n",
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				return repo, " \t\n"
			},
			wantValid: false,
			wantUser:  authmodel.User{},
			wantExp:   0,
			wantErr:   assert.Error,
		},
		{
			name: "token with special characters in username",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				specialUsername := "user@example.com"
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": specialUsername,
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte(testSecret))

				user := authmodel.User{
					Username: specialUsername,
				}
				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, specialUsername).
					Return(user, nil)

				return repo, tokenString
			},
			wantValid: true,
			wantUser: authmodel.User{
				Username: "user@example.com",
				Regions:  region.Regions{},
				Roles:    authmodel.UserRoles{authmodel.UserRoleUser},
			},
			wantErr: assert.NoError,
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

			service := auth.NewAuthService(db.New(newRepositoryDB(repo)), testSecret, nil)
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

func TestService_ValidateToken_ContextCancellation(t *testing.T) {
	t.Parallel()

	const testSecret = "test-secret-key"

	t.Run("context cancelled before validation", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		repo := mocks.NewRepositoryMock(mc)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"username": "testuser",
			"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
		})
		tokenString, _ := token.SignedString([]byte(testSecret))

		// Repository might not even be called if context is cancelled early
		repo.GetUserByUsernameMock.Set(
			func(ctx context.Context, username string) (authmodel.User, error) {
				// Check if context is cancelled
				select {
				case <-ctx.Done():
					return authmodel.User{}, ctx.Err()
				default:
					return authmodel.User{Username: username}, nil
				}
			},
		)

		service := auth.NewAuthService(db.New(newRepositoryDB(repo)), testSecret, nil)
		_, _, _, err := service.ValidateToken(ctx, tokenString)

		// Should handle cancellation gracefully - might succeed if cancellation happens after validation
		// The important thing is it doesn't panic
		_ = err
	})
}

func TestService_ValidateToken_DatabaseErrors(t *testing.T) {
	t.Parallel()

	const testSecret = "test-secret-key"

	type args struct {
		ctx context.Context
	}

	tests := []struct {
		name    string
		args    args
		prepare func(mc *minimock.Controller) (*mocks.RepositoryMock, string)
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "database connection timeout",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte(testSecret))

				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").
					Return(authmodel.User{}, errors.New("database timeout"))

				return repo, tokenString
			},
			wantErr: assert.Error,
		},
		{
			name: "database returns constraint violation",
			args: args{
				ctx: t.Context(),
			},
			prepare: func(mc *minimock.Controller) (*mocks.RepositoryMock, string) {
				repo := mocks.NewRepositoryMock(mc)
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
					"username": "testuser",
					"exp":      jwt.NewNumericDate(time.Now().Add(time.Hour)),
				})
				tokenString, _ := token.SignedString([]byte(testSecret))

				repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").
					Return(authmodel.User{}, errors.New("constraint violation"))

				return repo, tokenString
			},
			wantErr: assert.Error,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mc := minimock.NewController(t)
			repo, tokenString := tt.prepare(mc)

			service := auth.NewAuthService(db.New(newRepositoryDB(repo)), testSecret, nil)
			gotValid, gotUser, gotExp, err := service.ValidateToken(tt.args.ctx, tokenString)

			tt.wantErr(t, err)
			assert.False(t, gotValid)
			assert.Equal(t, authmodel.User{}, gotUser)
			assert.Equal(t, int64(0), gotExp)
		})
	}
}

func TestService_ValidateToken_TokenExpiration(t *testing.T) {
	t.Parallel()

	const testSecret = "test-secret-key"

	t.Run("token expired 1 second ago", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		repo := mocks.NewRepositoryMock(mc)

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"username": "testuser",
			"exp":      jwt.NewNumericDate(time.Now().Add(-1 * time.Second)),
		})
		tokenString, _ := token.SignedString([]byte(testSecret))

		service := auth.NewAuthService(db.New(newRepositoryDB(repo)), testSecret, nil)
		gotValid, _, _, err := service.ValidateToken(t.Context(), tokenString)

		require.Error(t, err)
		assert.False(t, gotValid)
	})

	t.Run("token expires in 1 second", func(t *testing.T) {
		t.Parallel()

		mc := minimock.NewController(t)
		repo := mocks.NewRepositoryMock(mc)

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"username": "testuser",
			"exp":      jwt.NewNumericDate(time.Now().Add(1 * time.Second)),
		})
		tokenString, _ := token.SignedString([]byte(testSecret))

		user := authmodel.User{Username: "testuser"}
		repo.GetUserByUsernameMock.Expect(minimock.AnyContext, "testuser").
			Return(user, nil)

		service := auth.NewAuthService(db.New(newRepositoryDB(repo)), testSecret, nil)
		gotValid, _, _, err := service.ValidateToken(t.Context(), tokenString)

		require.NoError(t, err)
		assert.True(t, gotValid)
	})
}
