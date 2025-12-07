package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DACA-Project/daca-api/internal/middleware"
	"github.com/DACA-Project/daca-api/internal/tools/human_error"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

func TestHumanErrorInterceptor_NoError(t *testing.T) {
	t.Parallel()

	interceptor := middleware.HumanErrorInterceptor()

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

func TestHumanErrorInterceptor_HumanError(t *testing.T) {
	t.Parallel()

	interceptor := middleware.HumanErrorInterceptor()

	humanErr := human_error.BadRequest(errors.New("bad input"), "Invalid request")
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return nil, humanErr
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.v1.TestService/TestMethod",
	}

	resp, err := interceptor(context.Background(), nil, info, handler)

	require.Error(t, err)
	assert.Nil(t, resp)

	var he *human_error.HumanError
	assert.True(t, errors.As(err, &he))
}

func TestHumanErrorInterceptor_NonHumanError(t *testing.T) {
	t.Parallel()

	interceptor := middleware.HumanErrorInterceptor()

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

	var he *human_error.HumanError
	assert.True(t, errors.As(err, &he))
}

func TestHumanErrorHTTPMiddleware_Success(t *testing.T) {
	t.Parallel()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
	})

	wrapped := middleware.HumanErrorHTTPMiddleware(handler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "success", rec.Body.String())
}

func TestHumanErrorHTTPMiddleware_ErrorWithJSON(t *testing.T) {
	t.Parallel()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error": "test"}`))
	})

	wrapped := middleware.HumanErrorHTTPMiddleware(handler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHumanErrorHTTPMiddleware_ErrorWithoutJSON(t *testing.T) {
	t.Parallel()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	wrapped := middleware.HumanErrorHTTPMiddleware(handler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestHumanErrorHTTPMiddleware_Write(t *testing.T) {
	t.Parallel()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("response body"))
	})

	wrapped := middleware.HumanErrorHTTPMiddleware(handler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "response body", rec.Body.String())
}

func TestHumanErrorHTTPMiddleware_ClientError(t *testing.T) {
	t.Parallel()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	wrapped := middleware.HumanErrorHTTPMiddleware(handler)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHumanErrorInterceptor_DifferentMethods(t *testing.T) {
	t.Parallel()

	interceptor := middleware.HumanErrorInterceptor()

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
				return nil, errors.New("test error")
			}

			info := &grpc.UnaryServerInfo{
				FullMethod: tc.method,
			}

			resp, err := interceptor(context.Background(), nil, info, handler)

			require.Error(t, err)
			assert.Nil(t, resp)
		})
	}
}
