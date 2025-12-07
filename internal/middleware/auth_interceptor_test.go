package middleware_test

import (
	"context"
	"errors"
	"testing"

	"github.com/DACA-Project/daca-api/internal/middleware"
	"github.com/DACA-Project/daca-api/internal/model/auth"
	"github.com/DACA-Project/daca-api/internal/model/region"
	"github.com/DACA-Project/daca-api/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestAuthInterceptor_PublicMethod(t *testing.T) {
	t.Parallel()

	validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
		t.Fatal("validateFunc should not be called for public methods")
		return false, auth.User{}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/auth.v1.AuthService/Login",
	}

	resp, err := interceptor(context.Background(), nil, info, handler)

	require.NoError(t, err)
	assert.Equal(t, "success", resp)
}

func TestAuthInterceptor_MissingMetadata(t *testing.T) {
	t.Parallel()

	validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
		return true, auth.User{Username: "testuser"}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	_, err := interceptor(context.Background(), nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_MissingAuthorizationHeader(t *testing.T) {
	t.Parallel()

	validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
		return true, auth.User{Username: "testuser"}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	_, err := interceptor(ctx, nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_InvalidAuthorizationFormat(t *testing.T) {
	t.Parallel()

	validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
		return true, auth.User{Username: "testuser"}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{
		"authorization": "InvalidFormat",
	})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	_, err := interceptor(ctx, nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_InvalidToken(t *testing.T) {
	t.Parallel()

	validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
		return false, auth.User{}, 0, errors.New("invalid token")
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{
		"authorization": "Bearer invalid-token",
	})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	_, err := interceptor(ctx, nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_EmptyUsername(t *testing.T) {
	t.Parallel()

	validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
		return true, auth.User{Username: ""}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{
		"authorization": "Bearer valid-token",
	})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	_, err := interceptor(ctx, nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_Success(t *testing.T) {
	t.Parallel()

	expectedUser := auth.User{
		ID:       1,
		Username: "testuser",
		Name:     "Test User",
		Regions:  region.Regions{1, 2},
		Roles:    auth.UserRoles{auth.UserRoleAdmin},
	}

	validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
		assert.Equal(t, "valid-token", token)
		return true, expectedUser, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		// Verify context values are set correctly
		userID := ctx.Value(context_info.UserIDContextKey)
		username := ctx.Value(context_info.UsernameContextKey)
		regions := ctx.Value(context_info.RegionsContextKey)
		name := ctx.Value(context_info.NameContextKey)
		roles := ctx.Value(context_info.RolesContextKey)

		assert.Equal(t, int32(1), userID)
		assert.Equal(t, "testuser", username)
		assert.Equal(t, region.Regions{1, 2}, regions)
		assert.Equal(t, "Test User", name)
		assert.Equal(t, auth.UserRoles{auth.UserRoleAdmin}, roles)

		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{
		"authorization": "Bearer valid-token",
	})
	ctx := metadata.NewIncomingContext(context.Background(), md)

	resp, err := interceptor(ctx, nil, info, handler)

	require.NoError(t, err)
	assert.Equal(t, "success", resp)
}

func TestAuthInterceptor_PublicMethods(t *testing.T) {
	t.Parallel()

	publicMethods := []string{
		"/auth.v1.AuthService/Login",
		"/auth.v1.AuthService/RefreshToken",
		"/auth.v1.AuthService/ValidateToken",
	}

	validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
		t.Fatal("validateFunc should not be called for public methods")
		return false, auth.User{}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	for _, method := range publicMethods {
		t.Run(method, func(t *testing.T) {
			t.Parallel()

			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				return "success", nil
			}

			info := &grpc.UnaryServerInfo{
				FullMethod: method,
			}

			resp, err := interceptor(context.Background(), nil, info, handler)

			require.NoError(t, err)
			assert.Equal(t, "success", resp)
		})
	}
}

func TestAuthInterceptor_ProtectedMethods(t *testing.T) {
	t.Parallel()

	protectedMethods := []string{
		"/contract.v1.ContractService/GetContract",
		"/export.v1.ExportService/Export",
		"/user.v1.UserService/GetUser",
	}

	for _, method := range protectedMethods {
		t.Run(method, func(t *testing.T) {
			t.Parallel()

			validateFunc := func(ctx context.Context, token string) (bool, auth.User, int64, error) {
				return true, auth.User{Username: "testuser"}, 0, nil
			}

			interceptor := middleware.AuthInterceptor(validateFunc)

			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				return "success", nil
			}

			info := &grpc.UnaryServerInfo{
				FullMethod: method,
			}

			md := metadata.New(map[string]string{
				"authorization": "Bearer valid-token",
			})
			ctx := metadata.NewIncomingContext(context.Background(), md)

			resp, err := interceptor(ctx, nil, info, handler)

			require.NoError(t, err)
			assert.Equal(t, "success", resp)
		})
	}
}
