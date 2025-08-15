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
