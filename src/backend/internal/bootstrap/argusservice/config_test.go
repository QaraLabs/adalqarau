package argusservice_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/argusservice"
)

func lookupFrom(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := argusservice.Load(lookupFrom(map[string]string{"ARGUS_AUTH_TOKEN": strings.Repeat("a", 32)}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != ":7100" || cfg.ClickHouseAddr != "localhost:9000" || cfg.ClickHouseDatabase != "argus" {
		t.Errorf("addresses: %+v", cfg)
	}
	if cfg.BuildRetention != 3 || cfg.OpenBuildTTL != 72*time.Hour || cfg.ShutdownTimeout != 30*time.Second {
		t.Errorf("lifecycle: %+v", cfg)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("log level: %v", cfg.LogLevel)
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	t.Parallel()

	_, err := argusservice.Load(lookupFrom(map[string]string{
		"ARGUS_AUTH_TOKEN":       "short",
		"ARGUS_BUILD_RETENTION":  "0",
		"ARGUS_LOG_LEVEL":        "loud",
		"ARGUS_OPEN_BUILD_TTL":   "soon",
		"ARGUS_SHUTDOWN_TIMEOUT": "-1s",
	}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{
		"ARGUS_AUTH_TOKEN", "ARGUS_BUILD_RETENTION", "ARGUS_LOG_LEVEL", "ARGUS_OPEN_BUILD_TTL", "ARGUS_SHUTDOWN_TIMEOUT",
	} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
}
