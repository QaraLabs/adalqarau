package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DACA-Project/daca-api/internal/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type requestIDTestCase struct {
	name                   string
	existingRequestID      string
	existingCorrelationID  string
	expectNewRequestID     bool
	expectNewCorrelationID bool
}

func TestRequestIDHTTPMiddleware(t *testing.T) {
	testCases := []requestIDTestCase{
		{
			name:                   "no existing IDs",
			expectNewRequestID:     true,
			expectNewCorrelationID: true,
		},
		{
			name:                   "existing request ID only",
			existingRequestID:      "test-req-id",
			expectNewRequestID:     false,
			expectNewCorrelationID: true,
		},
		{
			name:                   "existing correlation ID only",
			existingCorrelationID:  "test-corr-id",
			expectNewRequestID:     true,
			expectNewCorrelationID: false,
		},
		{
			name:                   "both existing IDs",
			existingRequestID:      "test-req-id",
			existingCorrelationID:  "test-corr-id",
			expectNewRequestID:     false,
			expectNewCorrelationID: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testRequestIDHTTPMiddlewareCase(t, tc)
		})
	}
}

func testRequestIDHTTPMiddlewareCase(t *testing.T, tc requestIDTestCase) {
	t.Helper()

	handler := middleware.RequestIDHTTPMiddleware(createTestHandler(t, tc))
	req := createTestRequest(tc)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assertResponseHeaders(t, rr, tc)
}

func createTestHandler(t *testing.T, tc requestIDTestCase) http.HandlerFunc {
	t.Helper()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := middleware.GetRequestID(r.Context())
		correlationID := middleware.GetCorrelationID(r.Context())

		assert.NotEmpty(t, requestID)
		assert.NotEmpty(t, correlationID)

		assertExpectedIDs(t, tc, requestID, correlationID)
		w.WriteHeader(http.StatusOK)
	})
}

func createTestRequest(tc requestIDTestCase) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	if tc.existingRequestID != "" {
		req.Header.Set(middleware.RequestIDHeader, tc.existingRequestID)
	}
	if tc.existingCorrelationID != "" {
		req.Header.Set(middleware.CorrelationIDHeader, tc.existingCorrelationID)
	}
	return req
}

func assertExpectedIDs(t *testing.T, tc requestIDTestCase, requestID, correlationID string) {
	t.Helper()

	if tc.expectNewRequestID {
		assert.NotEqual(t, tc.existingRequestID, requestID)
	} else {
		assert.Equal(t, tc.existingRequestID, requestID)
	}

	if tc.expectNewCorrelationID {
		assert.NotEqual(t, tc.existingCorrelationID, correlationID)
	} else {
		assert.Equal(t, tc.existingCorrelationID, correlationID)
	}
}

func assertResponseHeaders(t *testing.T, rr *httptest.ResponseRecorder, tc requestIDTestCase) {
	t.Helper()

	assert.NotEmpty(t, rr.Header().Get(middleware.RequestIDHeader))
	assert.NotEmpty(t, rr.Header().Get(middleware.CorrelationIDHeader))

	if tc.existingRequestID != "" {
		assert.Equal(t, tc.existingRequestID, rr.Header().Get(middleware.RequestIDHeader))
	}
	if tc.existingCorrelationID != "" {
		assert.Equal(t, tc.existingCorrelationID, rr.Header().Get(middleware.CorrelationIDHeader))
	}
}

func TestRequestIDGRPCInterceptor(t *testing.T) {
	interceptor := middleware.RequestIDGRPCInterceptor()

	t.Run("no existing metadata", func(t *testing.T) {
		ctx := t.Context()
		info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}

		handler := func(ctx context.Context, _ any) (any, error) {
			requestID := middleware.GetRequestID(ctx)
			correlationID := middleware.GetCorrelationID(ctx)

			assert.NotEmpty(t, requestID)
			assert.NotEmpty(t, correlationID)
			assert.Len(t, requestID, 16) // 8 bytes = 16 hex chars
			assert.Len(t, correlationID, 16)

			return "response", nil
		}

		resp, err := interceptor(ctx, "request", info, handler)
		require.NoError(t, err)
		assert.Equal(t, "response", resp)
	})

	t.Run("existing metadata", func(t *testing.T) {
		md := metadata.Pairs(
			middleware.RequestIDHeader, "existing-req-id",
			middleware.CorrelationIDHeader, "existing-corr-id",
		)
		ctx := metadata.NewIncomingContext(t.Context(), md)
		info := &grpc.UnaryServerInfo{FullMethod: "/test.Service/Method"}

		handler := func(ctx context.Context, _ any) (any, error) {
			requestID := middleware.GetRequestID(ctx)
			correlationID := middleware.GetCorrelationID(ctx)

			assert.Equal(t, "existing-req-id", requestID)
			assert.Equal(t, "existing-corr-id", correlationID)

			return "response", nil
		}

		resp, err := interceptor(ctx, "request", info, handler)
		require.NoError(t, err)
		assert.Equal(t, "response", resp)
	})
}

func TestGetRequestIDAndCorrelationID(t *testing.T) {
	t.Run("context without IDs", func(t *testing.T) {
		ctx := t.Context()
		assert.Empty(t, middleware.GetRequestID(ctx))
		assert.Empty(t, middleware.GetCorrelationID(ctx))
	})

	t.Run("context with IDs", func(t *testing.T) {
		ctx := t.Context()
		ctx = middleware.WithRequestID(ctx, "test-request-id")
		ctx = middleware.WithCorrelationID(ctx, "test-correlation-id")

		assert.Equal(t, "test-request-id", middleware.GetRequestID(ctx))
		assert.Equal(t, "test-correlation-id", middleware.GetCorrelationID(ctx))
	})
}

// Note: Tests for private functions (generateID, getFirstMetadataValue)
// are indirectly covered by the public API tests above.
