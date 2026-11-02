package middleware_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/stretchr/testify/assert"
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

	handler := middleware.RequestIDHTTPMiddleware(slog.New(slog.DiscardHandler), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := createTestRequest(tc)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	assertResponseHeaders(t, rr, tc)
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
