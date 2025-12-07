package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DACA-Project/daca-api/internal/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestLoggingInterceptor_Success(t *testing.T) {
	t.Parallel()

	interceptor := middleware.LoggingInterceptor()

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.v1.TestService/TestMethod",
	}

	resp, err := interceptor(context.Background(), nil, info, handler)

	require.NoError(t, err)
	assert.Equal(t, "success", resp)
}

func TestLoggingInterceptor_Error(t *testing.T) {
	t.Parallel()

	interceptor := middleware.LoggingInterceptor()

	expectedErr := status.Error(codes.Internal, "test error")
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return nil, expectedErr
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.v1.TestService/TestMethod",
	}

	resp, err := interceptor(context.Background(), nil, info, handler)

	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, expectedErr, err)
}

func TestLoggingInterceptor_DifferentMethods(t *testing.T) {
	t.Parallel()

	interceptor := middleware.LoggingInterceptor()

	testCases := []struct {
		name   string
		method string
	}{
		{"auth method", "/auth.v1.AuthService/Login"},
		{"contract method", "/contract.v1.ContractService/GetContract"},
		{"export method", "/export.v1.ExportService/Export"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				return "response", nil
			}

			info := &grpc.UnaryServerInfo{
				FullMethod: tc.method,
			}

			resp, err := interceptor(context.Background(), nil, info, handler)

			require.NoError(t, err)
			assert.Equal(t, "response", resp)
		})
	}
}

func TestLoggingHTTPMiddleware_Success(t *testing.T) {
	t.Parallel()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	wrapped := middleware.LoggingHTTPMiddleware(handler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "OK", rec.Body.String())
}

func TestLoggingHTTPMiddleware_DifferentMethods(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		method string
		path   string
	}{
		{"GET request", http.MethodGet, "/api/contracts"},
		{"POST request", http.MethodPost, "/api/auth/login"},
		{"PUT request", http.MethodPut, "/api/users/1"},
		{"DELETE request", http.MethodDelete, "/api/users/1"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			wrapped := middleware.LoggingHTTPMiddleware(handler)

			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()

			wrapped.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code)
		})
	}
}

func TestLoggingHTTPMiddleware_WithQueryParams(t *testing.T) {
	t.Parallel()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	wrapped := middleware.LoggingHTTPMiddleware(handler)

	req := httptest.NewRequest(http.MethodGet, "/api/contracts?page=1&limit=10", nil)
	req.Header.Set("User-Agent", "TestClient/1.0")
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestLoggingHTTPMiddleware_ErrorStatusCodes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		statusCode int
	}{
		{"bad request", http.StatusBadRequest},
		{"unauthorized", http.StatusUnauthorized},
		{"not found", http.StatusNotFound},
		{"internal error", http.StatusInternalServerError},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
			})

			wrapped := middleware.LoggingHTTPMiddleware(handler)

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			rec := httptest.NewRecorder()

			wrapped.ServeHTTP(rec, req)

			assert.Equal(t, tc.statusCode, rec.Code)
		})
	}
}

func TestLoggingInterceptor_NonGRPCError(t *testing.T) {
	t.Parallel()

	interceptor := middleware.LoggingInterceptor()

	standardErr := errors.New("standard error")
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return nil, standardErr
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.v1.TestService/TestMethod",
	}

	resp, err := interceptor(context.Background(), nil, info, handler)

	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, standardErr, err)
}
