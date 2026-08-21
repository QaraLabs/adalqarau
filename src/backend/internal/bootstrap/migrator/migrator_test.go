package migrator

import (
	"strings"
	"testing"
)

func TestRunRequiresDatabaseEnvironment(t *testing.T) {
	for _, name := range []string{"DB_USER", "DB_PASSWORD", "DB_NAME", "DB_HOST", "DB_PORT"} {
		t.Setenv(name, "")
	}

	err := Run(t.Context())
	if err == nil || !strings.Contains(err.Error(), "DB_USER") {
		t.Fatalf("Run() error = %v, want required database settings error", err)
	}
}
