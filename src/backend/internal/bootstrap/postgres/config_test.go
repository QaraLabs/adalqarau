package postgres

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestApplyPoolEnvironment(t *testing.T) {
	t.Setenv("DB_MAX_CONNS", "12")
	t.Setenv("DB_MIN_CONNS", "2")
	t.Setenv("DB_HEALTH_CHECK_PERIOD", "15s")

	cfg, err := pgxpool.ParseConfig("postgres://user@localhost/database")
	if err != nil {
		t.Fatal(err)
	}
	if err = applyPoolEnvironment(cfg, Profile{MaxConns: 4}); err != nil {
		t.Fatalf("applyPoolEnvironment() error = %v", err)
	}
	if cfg.MaxConns != 12 || cfg.MinConns != 2 {
		t.Fatalf("connection limits = (%d, %d), want (12, 2)", cfg.MaxConns, cfg.MinConns)
	}
	if cfg.HealthCheckPeriod != 15*time.Second {
		t.Fatalf("health check period = %s, want 15s", cfg.HealthCheckPeriod)
	}
}

func TestApplyPoolEnvironmentRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{name: "negative connections", key: "DB_MAX_CONNS", value: "-1"},
		{name: "invalid duration", key: "DB_HEALTH_CHECK_PERIOD", value: "later"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.value)
			cfg, err := pgxpool.ParseConfig("postgres://user@localhost/database")
			if err != nil {
				t.Fatal(err)
			}
			err = applyPoolEnvironment(cfg, Profile{})
			if err == nil || !strings.Contains(err.Error(), tt.key) {
				t.Fatalf("applyPoolEnvironment() error = %v, want %s error", err, tt.key)
			}
		})
	}
}
