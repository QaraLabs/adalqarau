package middleware_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/stretchr/testify/assert"
)

func TestRealIPHTTPMiddleware(t *testing.T) {
	cfg := &middleware.RealIPConfig{
		TrustedProxies: []string{
			"127.0.0.1",
			"192.168.1.1",
			"10.0.0.0/8",
		},
		IPHeaders: []string{
			middleware.CloudflareConnectingIP,
			middleware.RealIPHeader,
			middleware.ForwardedForHeader,
			middleware.ForwardedHeader,
		},
	}

	testCases := []struct {
		name        string
		remoteAddr  string
		headers     map[string]string
		expectedIP  string
		description string
	}{
		{
			name:        "direct connection",
			remoteAddr:  "203.0.113.195:12345",
			expectedIP:  "203.0.113.195",
			description: "Direct connection should use remote address",
		},
		{
			name:       "trusted proxy with X-Real-IP",
			remoteAddr: "127.0.0.1:12345",
			headers: map[string]string{
				middleware.RealIPHeader: "203.0.113.195",
			},
			expectedIP:  "203.0.113.195",
			description: "Trusted proxy should use X-Real-IP header",
		},
		{
			name:       "trusted proxy with X-Forwarded-For",
			remoteAddr: "192.168.1.1:12345",
			headers: map[string]string{
				middleware.ForwardedForHeader: "203.0.113.195, 192.168.1.2",
			},
			expectedIP:  "203.0.113.195",
			description: "Should extract first IP from X-Forwarded-For",
		},
		{
			name:       "trusted proxy with Cloudflare header",
			remoteAddr: "127.0.0.1:12345",
			headers: map[string]string{
				middleware.CloudflareConnectingIP: "203.0.113.195",
				middleware.RealIPHeader:           "192.168.1.100",
			},
			expectedIP:  "203.0.113.195",
			description: "Should prefer Cloudflare header over X-Real-IP",
		},
		{
			name:       "trusted proxy with Forwarded header",
			remoteAddr: "10.1.1.1:12345",
			headers: map[string]string{
				middleware.ForwardedHeader: "for=203.0.113.195;proto=http;by=10.1.1.1",
			},
			expectedIP:  "203.0.113.195",
			description: "Should extract IP from Forwarded header",
		},
		{
			name:       "untrusted proxy ignores headers",
			remoteAddr: "203.0.113.100:12345",
			headers: map[string]string{
				middleware.RealIPHeader: "192.168.1.100",
			},
			expectedIP:  "203.0.113.100",
			description: "Untrusted proxy should ignore headers",
		},
		{
			name:       "trusted proxy with no valid headers",
			remoteAddr: "127.0.0.1:12345",
			headers: map[string]string{
				"X-Custom-Header": "some-value",
			},
			expectedIP:  "127.0.0.1",
			description: "Should fallback to remote address when no valid headers",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			handler := middleware.RealIPHTTPMiddleware(
				slog.New(slog.DiscardHandler),
				cfg,
			)(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					realIP := middleware.GetRealIP(r.Context())
					assert.Equal(t, tc.expectedIP, realIP, tc.description)
					w.WriteHeader(http.StatusOK)
				}),
			)

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.RemoteAddr = tc.remoteAddr

			for key, value := range tc.headers {
				req.Header.Set(key, value)
			}

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusOK, rr.Code)
		})
	}
}

// Note: Tests for private functions (extractFirstValidIP, extractFromForwarded,
// parseTrustedNetworks, isTrustedProxy) are indirectly covered by the public API tests above.

func TestDefaultRealIPConfig(t *testing.T) {
	cfg := middleware.DefaultRealIPConfig()

	assert.NotNil(t, cfg)
	assert.NotEmpty(t, cfg.TrustedProxies)
	assert.NotEmpty(t, cfg.IPHeaders)

	// Check that common private networks are included
	assert.Contains(t, cfg.TrustedProxies, "127.0.0.1/8")
	assert.Contains(t, cfg.TrustedProxies, "10.0.0.0/8")
	assert.Contains(t, cfg.TrustedProxies, "192.168.0.0/16")

	// Check that common headers are included
	assert.Contains(t, cfg.IPHeaders, middleware.RealIPHeader)
	assert.Contains(t, cfg.IPHeaders, middleware.ForwardedForHeader)
	assert.Contains(t, cfg.IPHeaders, middleware.CloudflareConnectingIP)
}

func TestProductionRealIPConfig(t *testing.T) {
	trustedProxies := []string{"203.0.113.1", "203.0.113.2/32"}
	cfg := middleware.ProductionRealIPConfig(trustedProxies)

	assert.NotNil(t, cfg)
	assert.Equal(t, trustedProxies, cfg.TrustedProxies)
	assert.NotEmpty(t, cfg.IPHeaders)
}

func TestGetRealIP(t *testing.T) {
	t.Run("context without real IP", func(t *testing.T) {
		ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
		assert.Empty(t, middleware.GetRealIP(ctx))
	})

	t.Run("context with real IP", func(t *testing.T) {
		ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
		ctx = middleware.WithRealIP(ctx, "203.0.113.195")
		assert.Equal(t, "203.0.113.195", middleware.GetRealIP(ctx))
	})
}

func TestWithRealIP(t *testing.T) {
	ctx := httptest.NewRequest(http.MethodGet, "/", nil).Context()
	newCtx := middleware.WithRealIP(ctx, "203.0.113.195")

	assert.NotEqual(t, ctx, newCtx)
	assert.Equal(t, "203.0.113.195", middleware.GetRealIP(newCtx))
}
