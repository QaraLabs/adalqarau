package unloadexcel_test

import (
	"context"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	unloadexcelbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
)

func TestBuildServiceRequiresWorkerID(t *testing.T) {
	t.Parallel()

	svc, err := unloadexcelbootstrap.BuildService(context.Background(), &config.Config{}, unloadexcelbootstrap.Dependencies{})
	if err == nil || !strings.Contains(err.Error(), "worker ID is required") {
		t.Fatalf("BuildService() error = %v, want worker ID validation error", err)
	}
	if svc != nil {
		t.Fatal("BuildService() service must be nil when worker ID is missing")
	}
}
