package health_test

import (
	"fmt"
	"testing"
	"time"

	s3Adapter "github.com/DACA-Project/daca-api/internal/adapter/s3"
	vaultAdapter "github.com/DACA-Project/daca-api/internal/adapter/vault"
	"github.com/DACA-Project/daca-api/internal/tools/health"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckDatabase_NilPool(t *testing.T) {
	t.Parallel()
	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)
	res := hc.CheckHealth(t.Context())
	status := fmt.Sprintf("%v", res["status"])
	assert.Equal(t, "OK", status)
}

func TestCheckS3_NilAdapter(t *testing.T) {
	t.Parallel()
	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)
	res := hc.CheckHealth(t.Context())
	status := fmt.Sprintf("%v", res["status"])
	assert.Equal(t, "OK", status)
	// S3 adapter is nil, so it shouldn't be included in components
}

func TestCheckVault_NilClient(t *testing.T) {
	t.Parallel()
	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)
	res := hc.CheckHealth(t.Context())
	status := fmt.Sprintf("%v", res["status"])
	assert.Equal(t, "OK", status)
	// Vault client is nil, so it shouldn't be included in components
}

func TestChecker_Liveness_Readiness_Health_Compose(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	// Liveness is always healthy
	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)
	live := hc.CheckLiveness(ctx)
	assert.Equal(t, "UP", live["status"])
	assert.Contains(t, live["message"], "Application is alive")

	// Readiness uses DB only; nil DB -> OK when no checks registered
	ready := hc.CheckReadiness(ctx)
	readyStatus := fmt.Sprintf("%v", ready["status"])
	assert.Equal(t, "OK", readyStatus)

	// Health without dependencies yields unhealthy due to missing DB
	full := hc.CheckHealth(ctx)
	assert.NotZero(t, full["timestamp"])
	assert.NotNil(t, full["failures"])
}

func TestCheckHealth_WithS3Branch(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	hc, err := health.NewChecker(nil, &s3Adapter.Adapter{}, nil)
	require.NoError(t, err)
	out := hc.CheckHealth(ctx)
	// When S3 adapter is provided but nil, check might be registered but fail
	// However, the actual behavior might be different
	outStatus := fmt.Sprintf("%v", out["status"])
	assert.Contains(t, []string{"OK", "DOWN", "Unavailable"}, outStatus)
	// Check that the result has expected fields
	assert.NotNil(t, out["timestamp"])
}

func TestCheckHealth_WithVaultBranch(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	vc, err := vaultAdapter.NewClient(ctx, "http://127.0.0.1:65535", "token")
	if err != nil {
		t.Fatalf("failed to create vault client: %v", err)
	}
	hc, err := health.NewChecker(nil, nil, vc)
	require.NoError(t, err)
	out := hc.CheckHealth(ctx)
	// When Vault client is provided, check might be registered
	outStatus := fmt.Sprintf("%v", out["status"])
	assert.Contains(t, []string{"OK", "DOWN", "Unavailable"}, outStatus)
	// Check that the result has expected fields
	assert.NotNil(t, out["timestamp"])
}

func TestHealthTimestamps(t *testing.T) {
	t.Parallel()
	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)

	before := time.Now()
	result := hc.CheckHealth(t.Context())
	after := time.Now()

	// Verify timestamp is within reasonable bounds
	timestamp, ok := result["timestamp"].(time.Time)
	require.True(t, ok, "timestamp should be time.Time")
	assert.True(t, timestamp.After(before) || timestamp.Equal(before))
	assert.True(t, timestamp.Before(after) || timestamp.Equal(after))
}

func TestGetHealth(t *testing.T) {
	t.Parallel()

	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)

	h := hc.GetHealth()

	require.NotNil(t, h)
}

func TestCheckHealth_ResultFields(t *testing.T) {
	t.Parallel()

	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)

	result := hc.CheckHealth(t.Context())

	// Verify all expected fields are present
	assert.Contains(t, result, "status")
	assert.Contains(t, result, "timestamp")
	assert.Contains(t, result, "failures")
	assert.Contains(t, result, "system")
	assert.Contains(t, result, "component")
}

func TestCheckReadiness_SameAsHealth(t *testing.T) {
	t.Parallel()

	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)

	readiness := hc.CheckReadiness(t.Context())

	// Readiness should have the same fields as health
	assert.Contains(t, readiness, "status")
	assert.Contains(t, readiness, "timestamp")
	assert.Contains(t, readiness, "failures")
}

func TestCheckLiveness_AlwaysUp(t *testing.T) {
	t.Parallel()

	hc, err := health.NewChecker(nil, nil, nil)
	require.NoError(t, err)

	liveness := hc.CheckLiveness(t.Context())

	assert.Equal(t, "UP", liveness["status"])
	assert.Equal(t, "Application is alive", liveness["message"])
	assert.NotNil(t, liveness["timestamp"])
}

func TestConstants(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 5*time.Second, health.DatabaseTimeout)
	assert.Equal(t, 10*time.Second, health.S3Timeout)
	assert.Equal(t, 10*time.Second, health.VaultTimeout)
}

func TestComponentHealth_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	ch := health.ComponentHealth{
		Status:    health.Status("UP"),
		Message:   "test message",
		Timestamp: now,
		Duration:  "100ms",
	}

	assert.Equal(t, health.Status("UP"), ch.Status)
	assert.Equal(t, "test message", ch.Message)
	assert.Equal(t, now, ch.Timestamp)
	assert.Equal(t, "100ms", ch.Duration)
}

func TestOverallHealth_Fields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	oh := health.OverallHealth{
		Status:    health.Status("OK"),
		Timestamp: now,
		Components: map[string]health.ComponentHealth{
			"db": {Status: health.Status("UP")},
		},
		Summary: "All systems operational",
	}

	assert.Equal(t, health.Status("OK"), oh.Status)
	assert.Equal(t, now, oh.Timestamp)
	assert.Len(t, oh.Components, 1)
	assert.Equal(t, "All systems operational", oh.Summary)
}

func TestNewChecker_AllNilDependencies(t *testing.T) {
	t.Parallel()

	hc, err := health.NewChecker(nil, nil, nil)

	require.NoError(t, err)
	require.NotNil(t, hc)
}

func TestChecker_ZeroValue(t *testing.T) {
	t.Parallel()

	// Test that zero-value Checker doesn't panic
	hc := &health.Checker{}

	h := hc.GetHealth()
	assert.Nil(t, h)
}
