package health_test

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/health"
)

func TestHealthHandler(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		storageErr error
		status     int
	}{
		{"healthy", nil, http.StatusOK},
		{"storage unavailable", errors.New("storage unavailable"), http.StatusServiceUnavailable},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var storage health.S3HealthChecker
			if test.storageErr != nil {
				storage = mockS3HealthChecker{err: test.storageErr}
			}
			handler := health.NewHandler(slog.New(slog.DiscardHandler), health.NewCheckerWithQueries(slog.New(slog.DiscardHandler), nil, nil, storage))
			response := httptest.NewRecorder()
			handler.HealthHandler(response, httptest.NewRequest(http.MethodGet, "/health", nil))

			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
			if response.Header().Get("Cache-Control") != "no-cache, no-store, must-revalidate" {
				t.Fatalf("cache control = %q", response.Header().Get("Cache-Control"))
			}
			var body map[string]any
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body["status"] == nil {
				t.Fatal("missing health status")
			}
		})
	}
}
