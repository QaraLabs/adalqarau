package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/middleware"
	"github.com/stretchr/testify/assert"
)

func TestCORSMiddleware(t *testing.T) {
	testCases := []struct {
		name           string
		config         *middleware.CORSConfig
		method         string
		origin         string
		expectedStatus int
		checkHeaders   map[string]string
	}{
		{
			name:           "simple GET request with wildcard origin",
			config:         middleware.DefaultCORSConfig(),
			method:         http.MethodGet,
			origin:         "https://example.com",
			expectedStatus: http.StatusOK,
			checkHeaders: map[string]string{
				"Access-Control-Allow-Origin": "*",
			},
		},
		{
			name: "specific origin allowed",
			config: &middleware.CORSConfig{
				AllowedOrigins: []string{"https://example.com", "https://test.com"},
				AllowedMethods: []string{http.MethodGet, "POST"},
				AllowedHeaders: []string{"Content-Type"},
			},
			method:         http.MethodGet,
			origin:         "https://example.com",
			expectedStatus: http.StatusOK,
			checkHeaders: map[string]string{
				"Access-Control-Allow-Origin":  "https://example.com",
				"Access-Control-Allow-Methods": "GET, POST",
				"Access-Control-Allow-Headers": "Content-Type",
			},
		},
		{
			name: "origin not allowed",
			config: &middleware.CORSConfig{
				AllowedOrigins: []string{"https://allowed.com"},
				AllowedMethods: []string{http.MethodGet},
			},
			method:         http.MethodGet,
			origin:         "https://notallowed.com",
			expectedStatus: http.StatusOK,
			checkHeaders: map[string]string{
				"Access-Control-Allow-Origin": "", // Should not be set
			},
		},
		{
			name:           "preflight OPTIONS request",
			config:         middleware.DefaultCORSConfig(),
			method:         http.MethodOptions,
			origin:         "https://example.com",
			expectedStatus: http.StatusNoContent,
			checkHeaders: map[string]string{
				"Access-Control-Allow-Origin": "*",
			},
		},
		{
			name: "credentials allowed",
			config: &middleware.CORSConfig{
				AllowedOrigins:   []string{"https://example.com"},
				AllowedMethods:   []string{http.MethodGet},
				AllowCredentials: true,
			},
			method:         http.MethodGet,
			origin:         "https://example.com",
			expectedStatus: http.StatusOK,
			checkHeaders: map[string]string{
				"Access-Control-Allow-Origin":      "https://example.com",
				"Access-Control-Allow-Credentials": "true",
			},
		},
		{
			name: "exposed headers",
			config: &middleware.CORSConfig{
				AllowedOrigins: []string{"*"},
				ExposedHeaders: []string{"X-Request-ID", "X-Custom-Header"},
			},
			method:         http.MethodGet,
			origin:         "https://example.com",
			expectedStatus: http.StatusOK,
			checkHeaders: map[string]string{
				"Access-Control-Expose-Headers": "X-Request-ID, X-Custom-Header",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create test handler
			handler := middleware.CORSMiddleware(
				tc.config,
			)(
				http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte("OK"))
				}),
			)

			// Create request
			req := httptest.NewRequest(tc.method, "/test", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}

			rr := httptest.NewRecorder()

			// Execute request
			handler.ServeHTTP(rr, req)

			// Check status
			assert.Equal(t, tc.expectedStatus, rr.Code)

			// Check headers
			for headerName, expectedValue := range tc.checkHeaders {
				actualValue := rr.Header().Get(headerName)
				if expectedValue == "" {
					assert.Empty(t, actualValue, "Header %s should be empty", headerName)
				} else {
					assert.Equal(
						t,
						expectedValue,
						actualValue,
						"Header %s should match",
						headerName,
					)
				}
			}
		})
	}
}

func TestDefaultCORSConfig(t *testing.T) {
	cfg := middleware.DefaultCORSConfig()

	assert.NotNil(t, cfg)
	assert.Contains(t, cfg.AllowedOrigins, "*")
	assert.Contains(t, cfg.AllowedMethods, http.MethodGet)
	assert.Contains(t, cfg.AllowedMethods, "POST")
	assert.Contains(t, cfg.AllowedMethods, "PUT")
	assert.Contains(t, cfg.AllowedMethods, "DELETE")
	assert.Contains(t, cfg.AllowedMethods, http.MethodOptions)

	assert.Contains(t, cfg.AllowedHeaders, "Content-Type")
	assert.Contains(t, cfg.AllowedHeaders, "Authorization")
	assert.Contains(t, cfg.AllowedHeaders, "X-Request-ID")
	assert.Contains(t, cfg.AllowedHeaders, "X-Correlation-ID")

	assert.Contains(t, cfg.ExposedHeaders, "X-Request-ID")
	assert.Contains(t, cfg.ExposedHeaders, "X-Correlation-ID")

	assert.False(t, cfg.AllowCredentials)
	assert.Equal(t, 24*60*60, cfg.MaxAge) // 24 hours in seconds
}

func TestProductionCORSConfig(t *testing.T) {
	allowedOrigins := []string{"https://production.com", "https://api.production.com"}
	cfg := middleware.ProductionCORSConfig(allowedOrigins)

	assert.NotNil(t, cfg)
	assert.Equal(t, allowedOrigins, cfg.AllowedOrigins)
	assert.True(t, cfg.AllowCredentials)
	assert.NotEmpty(t, cfg.AllowedMethods)
	assert.NotEmpty(t, cfg.AllowedHeaders)
}

func TestProductionCORSConfigEmptyOrigins(t *testing.T) {
	cfg := middleware.ProductionCORSConfig(nil)

	assert.NotNil(t, cfg)
	// Should use default origins when none provided
	assert.Contains(t, cfg.AllowedOrigins, "*")
	assert.True(t, cfg.AllowCredentials)
}

func TestConfigFromEnv(t *testing.T) {
	c := &config.Config{} // Empty c for testing
	cfg := middleware.ConfigFromEnv(c)

	assert.NotNil(t, cfg)
	// Should return default configuration
	assert.Contains(t, cfg.AllowedOrigins, "*")
	assert.False(t, cfg.AllowCredentials)
}

// Note: Tests for private functions (setOriginHeader, handlePreflightRequest, contains)
// are indirectly covered by the public API tests above.
