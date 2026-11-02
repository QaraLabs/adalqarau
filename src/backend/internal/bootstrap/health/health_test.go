package health_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/health"
)

type mockS3HealthChecker struct {
	err error
}

func (m mockS3HealthChecker) HealthCheck(context.Context) error {
	return m.err
}

func TestCheckHealth(t *testing.T) {
	t.Parallel()

	checker := health.NewCheckerWithQueries(slog.New(slog.DiscardHandler), nil, nil, nil)

	result := checker.CheckHealth(t.Context())

	assert.Equal(t, "OK", result["status"])
	assert.Empty(t, result["failures"])
	assert.NotZero(t, result["timestamp"])
	assert.NotNil(t, result["component"])
}

func TestCheckHealthReportsDependencyFailure(t *testing.T) {
	t.Parallel()

	checker := health.NewCheckerWithQueries(slog.New(slog.DiscardHandler), nil, nil, mockS3HealthChecker{err: errors.New("storage unavailable")})

	result := checker.CheckHealth(t.Context())

	assert.Equal(t, "Unavailable", result["status"])
	assert.Equal(t, map[string]string{"s3": "storage unavailable"}, result["failures"])
}

func TestTimeouts(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 5*time.Second, health.DatabaseTimeout)
	assert.Equal(t, 10*time.Second, health.S3Timeout)
}
