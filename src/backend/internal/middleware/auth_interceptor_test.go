package middleware_test

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestAuthInterceptor_PublicMethod(t *testing.T) {
	t.Parallel()

	validateFunc := func(_ context.Context, _ string) (bool, auth.User, int64, error) {
		t.Fatal("validateFunc should not be called for public methods")
		return false, auth.User{}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(_ context.Context, _ interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/auth.v1.AuthService/Login",
	}

	resp, err := interceptor(t.Context(), nil, info, handler)

	require.NoError(t, err)
	assert.Equal(t, "success", resp)
}

func TestAuthInterceptor_MissingMetadata(t *testing.T) {
	t.Parallel()

	validateFunc := func(_ context.Context, _ string) (bool, auth.User, int64, error) {
		return true, auth.User{Username: "testuser"}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(_ context.Context, _ interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	_, err := interceptor(t.Context(), nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_MissingAuthorizationHeader(t *testing.T) {
	t.Parallel()

	validateFunc := func(_ context.Context, _ string) (bool, auth.User, int64, error) {
		return true, auth.User{Username: "testuser"}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(_ context.Context, _ interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{})
	ctx := metadata.NewIncomingContext(t.Context(), md)

	_, err := interceptor(ctx, nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_InvalidAuthorizationFormat(t *testing.T) {
	t.Parallel()

	validateFunc := func(_ context.Context, _ string) (bool, auth.User, int64, error) {
		return true, auth.User{Username: "testuser"}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(_ context.Context, _ interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{
		"authorization": "InvalidFormat",
	})
	ctx := metadata.NewIncomingContext(t.Context(), md)

	_, err := interceptor(ctx, nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_InvalidToken(t *testing.T) {
	t.Parallel()

	validateFunc := func(_ context.Context, _ string) (bool, auth.User, int64, error) {
		return false, auth.User{}, 0, errors.New("invalid token")
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(_ context.Context, _ interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{
		"authorization": "Bearer invalid-token",
	})
	ctx := metadata.NewIncomingContext(t.Context(), md)

	_, err := interceptor(ctx, nil, info, handler)

	require.Error(t, err)
}

func TestAuthInterceptor_EmptyUsername(t *testing.T) {
	t.Parallel()

	validateFunc := func(_ context.Context, _ string) (bool, auth.User, int64, error) {
		return true, auth.User{Username: ""}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(_ context.Context, _ interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{
		"authorization": "Bearer valid-token",
	})
	ctx := metadata.NewIncomingContext(t.Context(), md)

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

	validateFunc := func(_ context.Context, token string) (bool, auth.User, int64, error) {
		assert.Equal(t, "valid-token", token)
		return true, expectedUser, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	handler := func(ctx context.Context, _ interface{}) (interface{}, error) {
		info, err := context_info.GetContextInfo(ctx)
		require.NoError(t, err)
		assert.Equal(t, &context_info.ContextInfo{
			UserID:   1,
			Username: "testuser",
			Name:     "Test User",
			Regions:  region.Regions{1, 2},
			Roles:    auth.UserRoles{auth.UserRoleAdmin},
		}, info)

		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/contract.v1.ContractService/GetContract",
	}

	md := metadata.New(map[string]string{
		"authorization": "Bearer valid-token",
	})
	ctx := metadata.NewIncomingContext(t.Context(), md)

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

	validateFunc := func(_ context.Context, _ string) (bool, auth.User, int64, error) {
		t.Fatal("validateFunc should not be called for public methods")
		return false, auth.User{}, 0, nil
	}

	interceptor := middleware.AuthInterceptor(validateFunc)

	for _, method := range publicMethods {
		t.Run(method, func(t *testing.T) {
			t.Parallel()

			handler := func(_ context.Context, _ interface{}) (interface{}, error) {
				return "success", nil
			}

			info := &grpc.UnaryServerInfo{
				FullMethod: method,
			}

			resp, err := interceptor(t.Context(), nil, info, handler)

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

			validateFunc := func(_ context.Context, _ string) (bool, auth.User, int64, error) {
				return true, auth.User{Username: "testuser"}, 0, nil
			}

			interceptor := middleware.AuthInterceptor(validateFunc)

			handler := func(_ context.Context, _ interface{}) (interface{}, error) {
				return "success", nil
			}

			info := &grpc.UnaryServerInfo{
				FullMethod: method,
			}

			md := metadata.New(map[string]string{
				"authorization": "Bearer valid-token",
			})
			ctx := metadata.NewIncomingContext(t.Context(), md)

			resp, err := interceptor(ctx, nil, info, handler)

			require.NoError(t, err)
			assert.Equal(t, "success", resp)
		})
	}
}
