package postgres

import (
	"bufio"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go"
	postgrescontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestStorageTuningSettingsMatchPostgreSQL18RuntimeProfile(t *testing.T) {
	t.Parallel()

	want := map[string]string{
		"wal_compression":        "pglz",
		"checkpoint_timeout":     "15min",
		"max_wal_size":           "8GB",
		"min_wal_size":           "2GB",
		"log_temp_files":         "64MB",
		"autovacuum_max_workers": "3",
	}

	for _, path := range []string{
		"postgresql.conf",
		filepath.Join("..", "..", "..", "infra", "production", "postgres", "postgresql.conf"),
	} {
		path := path
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			settings := readPostgreSQLSettings(t, path)
			for name, value := range want {
				if got := settings[name]; got != value {
					t.Errorf("%s = %q, want %q", name, got, value)
				}
			}
		})
	}
}

func TestPostgreSQL18LoadsStorageTuningContextsWithoutPendingRestart(t *testing.T) {
	t.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	testcontainers.SkipIfProviderIsNotHealthy(t)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	configPath, err := filepath.Abs("postgresql.conf")
	if err != nil {
		t.Fatalf("resolve PostgreSQL config path: %v", err)
	}
	container, err := postgrescontainer.Run(
		ctx,
		"postgres:18.4@sha256:3a82e1f56c8f0f5616a11103ac3d47e632c3938698946a7ad26da0df1334744a",
		postgrescontainer.WithConfigFile(configPath),
		postgrescontainer.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start PostgreSQL 18.4 with repository config: %v", err)
	}
	testcontainers.CleanupContainer(t, container)

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("get PostgreSQL 18.4 connection string: %v", err)
	}
	database, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL 18.4: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("close PostgreSQL 18.4: %v", closeErr)
		}
	})

	var serverVersion int
	if err = database.QueryRowContext(
		ctx,
		"SELECT current_setting('server_version_num')::integer",
	).Scan(&serverVersion); err != nil {
		t.Fatalf("read PostgreSQL server version: %v", err)
	}
	if serverVersion < 180000 || serverVersion >= 190000 {
		t.Fatalf("server_version_num = %d, want PostgreSQL major 18", serverVersion)
	}

	type runtimeSetting struct {
		setting string
		unit    string
		context string
	}
	want := map[string]runtimeSetting{
		"wal_compression":        {setting: "pglz", context: "superuser"},
		"checkpoint_timeout":     {setting: "900", unit: "s", context: "sighup"},
		"max_wal_size":           {setting: "8192", unit: "MB", context: "sighup"},
		"min_wal_size":           {setting: "2048", unit: "MB", context: "sighup"},
		"log_temp_files":         {setting: "65536", unit: "kB", context: "superuser"},
		"autovacuum_max_workers": {setting: "3", context: "sighup"},
	}

	rows, err := database.QueryContext(ctx, `
		SELECT name, setting, COALESCE(unit, ''), context, pending_restart
		FROM pg_catalog.pg_settings
		WHERE name IN (
			'wal_compression',
			'checkpoint_timeout',
			'max_wal_size',
			'min_wal_size',
			'log_temp_files',
			'autovacuum_max_workers'
		)
	`)
	if err != nil {
		t.Fatalf("query PostgreSQL storage settings: %v", err)
	}
	defer rows.Close()

	seen := make(map[string]bool, len(want))
	for rows.Next() {
		var name, setting, unit, settingContext string
		var pendingRestart bool
		if scanErr := rows.Scan(&name, &setting, &unit, &settingContext, &pendingRestart); scanErr != nil {
			t.Fatalf("scan PostgreSQL storage setting: %v", scanErr)
		}
		expected, ok := want[name]
		if !ok {
			t.Fatalf("unexpected PostgreSQL storage setting %s", name)
		}
		seen[name] = true
		if setting != expected.setting || unit != expected.unit || settingContext != expected.context {
			t.Errorf(
				"%s = (%s, %s, %s), want (%s, %s, %s)",
				name,
				setting,
				unit,
				settingContext,
				expected.setting,
				expected.unit,
				expected.context,
			)
		}
		if pendingRestart {
			t.Errorf("%s unexpectedly has pending_restart", name)
		}
	}
	if err = rows.Err(); err != nil {
		t.Fatalf("iterate PostgreSQL storage settings: %v", err)
	}
	if len(seen) != len(want) {
		t.Fatalf("observed %d storage settings, want %d", len(seen), len(want))
	}

	var configErrors int
	if err = database.QueryRowContext(ctx, `
		SELECT count(*)
		FROM pg_catalog.pg_file_settings
		WHERE sourcefile = current_setting('config_file')
		  AND error IS NOT NULL
	`).Scan(&configErrors); err != nil {
		t.Fatalf("inspect loaded PostgreSQL config: %v", err)
	}
	if configErrors != 0 {
		t.Fatalf("loaded PostgreSQL config has %d errors", configErrors)
	}
}

func readPostgreSQLSettings(t *testing.T, path string) map[string]string {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			t.Errorf("close %s: %v", path, closeErr)
		}
	}()

	settings := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(strings.SplitN(scanner.Text(), "#", 2)[0])
		if line == "" {
			continue
		}
		name, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		name = strings.TrimSpace(name)
		if _, exists := settings[name]; exists {
			t.Fatalf("%s defines %s more than once", path, name)
		}
		settings[name] = strings.TrimSpace(value)
	}
	if scanErr := scanner.Err(); scanErr != nil {
		t.Fatalf("scan %s: %v", path, scanErr)
	}
	return settings
}
