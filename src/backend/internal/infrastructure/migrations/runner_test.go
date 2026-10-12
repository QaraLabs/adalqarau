package migrations

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestConfigFromEnvUsesNamedDefaults(t *testing.T) {
	t.Setenv("MIGRATION_PATH", "")
	t.Setenv("MIGRATION_OVERALL_TIMEOUT", "")
	t.Setenv("MIGRATION_CONNECT_TIMEOUT", "")
	t.Setenv("MIGRATION_LOCK_TIMEOUT", "")
	t.Setenv("MIGRATION_DDL_LOCK_TIMEOUT", "")
	t.Setenv("MIGRATION_STATEMENT_TIMEOUT", "")
	t.Setenv("MIGRATION_UNLOCK_TIMEOUT", "")

	cfg, err := ConfigFromEnv("postgres://user:pass@localhost/db")
	if err != nil {
		t.Fatalf("ConfigFromEnv() error = %v", err)
	}
	if cfg.Path != DefaultPath || cfg.OverallTimeout != DefaultOverallTimeout ||
		cfg.ConnectTimeout != DefaultConnectTimeout || cfg.LockTimeout != DefaultLockTimeout ||
		cfg.StatementTimeout != DefaultStatementTimeout {
		t.Fatalf("ConfigFromEnv() = %+v, want named defaults", cfg)
	}
}

func TestConfigFromEnvRejectsInvalidTimeout(t *testing.T) {
	t.Setenv("MIGRATION_OVERALL_TIMEOUT", "not-a-duration")
	_, err := ConfigFromEnv("postgres://user:pass@localhost/db")
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("ConfigFromEnv() error = %v, want ErrInvalidConfig", err)
	}
}

func TestDSNWithTimeoutsConfiguresConnectionAndSessionTimeouts(t *testing.T) {
	cfg := Config{
		DSN:              "postgres://user:pass@localhost/db?sslmode=disable",
		Path:             DefaultPath,
		OverallTimeout:   time.Minute,
		ConnectTimeout:   1500 * time.Millisecond,
		LockTimeout:      2 * time.Second,
		StatementTimeout: 3 * time.Minute,
	}

	dsn, err := dsnWithTimeouts(cfg)
	if err != nil {
		t.Fatalf("dsnWithTimeouts() error = %v", err)
	}
	for _, want := range []string{
		"connect_timeout=2",
		"options=-c%20lock_timeout%3D2000ms%20-c%20statement_timeout%3D180000ms",
	} {
		if !strings.Contains(dsn, want) {
			t.Errorf("dsn = %q, missing %q", dsn, want)
		}
	}
}

func TestPostgresDurationClampsSubMillisecondValues(t *testing.T) {
	if got := postgresDuration(500 * time.Microsecond); got != "1ms" {
		t.Fatalf("postgresDuration() = %q, want 1ms", got)
	}
}

func TestRunHonorsAlreadyCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Run(ctx, Config{
		DSN:              "postgres://user:pass@localhost/db",
		Path:             DefaultPath,
		OverallTimeout:   time.Minute,
		ConnectTimeout:   time.Minute,
		LockTimeout:      time.Minute,
		StatementTimeout: time.Minute,
	})
	if err == nil {
		t.Fatal("Run() error = nil, want canceled context error")
	}
	if !strings.Contains(err.Error(), "ping migration database") {
		t.Fatalf("Run() error = %v, want bounded ping failure", err)
	}
}
