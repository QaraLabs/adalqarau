package config

import (
	"strings"
	"testing"
)

func TestE2ELifecycleDatabaseSettingsFromEnv(t *testing.T) {
	t.Run("disabled needs no direct database", func(t *testing.T) {
		t.Setenv("E2E_LIFECYCLE_DATABASE_URL", "")
		settings, err := E2ELifecycleDatabaseSettingsFromEnv(false)
		if err != nil || settings.DSN != "" {
			t.Fatalf("disabled settings = %+v, %v", settings, err)
		}
	})

	t.Run("enabled requires direct database", func(t *testing.T) {
		t.Setenv("E2E_LIFECYCLE_DATABASE_URL", "")
		_, err := E2ELifecycleDatabaseSettingsFromEnv(true)
		if err == nil || !strings.Contains(err.Error(), "E2E_LIFECYCLE_DATABASE_URL") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("requires pool headroom", func(t *testing.T) {
		t.Setenv("E2E_LIFECYCLE_DATABASE_URL", "postgres://user:pass@db:5432/app")
		t.Setenv("E2E_LIFECYCLE_DB_MAX_CONNS", "2")
		_, err := E2ELifecycleDatabaseSettingsFromEnv(true)
		if err == nil || !strings.Contains(err.Error(), "between 4 and 64") {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("accepts bounded direct pool", func(t *testing.T) {
		t.Setenv("E2E_LIFECYCLE_DATABASE_URL", "postgres://user:pass@db:5432/app")
		t.Setenv("E2E_LIFECYCLE_DB_MAX_CONNS", "6")
		settings, err := E2ELifecycleDatabaseSettingsFromEnv(true)
		if err != nil || settings.MaxConns != 6 {
			t.Fatalf("settings = %+v, %v", settings, err)
		}
	})
}
