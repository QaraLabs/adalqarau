package analyticsservice

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

// Config is everything the process needs to start. The analytics service has no
// configuration file: business parameters arrive with each request, so what
// remains is where to listen and where ClickHouse is.
type Config struct {
	// ListenAddr is the address the Connect server binds.
	ListenAddr string
	// AuthToken is the bearer token the API presents on every call.
	AuthToken string
	LogLevel  slog.Level

	ClickHouseAddr     string
	ClickHouseUser     string
	ClickHousePassword string
	// ClickHouseDatabase is the base database; build databases are prefixed
	// with its name.
	ClickHouseDatabase string

	// BuildRetention is how many published builds are kept.
	BuildRetention int
	// OpenBuildTTL is how long an unpublished build survives.
	OpenBuildTTL time.Duration
	// ShutdownTimeout bounds how long in-flight requests may finish.
	ShutdownTimeout time.Duration
}

// minAuthTokenLength rejects placeholder tokens: the token is the only thing
// between the internal network and every region's data.
const minAuthTokenLength = 32

// Load reads the configuration through lookup, which is os.LookupEnv in
// production.
func Load(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{
		ListenAddr:         stringOr(lookup, "ANALYTICS_LISTEN_ADDR", ":7100"),
		AuthToken:          stringOr(lookup, "ANALYTICS_AUTH_TOKEN", ""),
		ClickHouseAddr:     stringOr(lookup, "ANALYTICS_CLICKHOUSE_ADDR", "localhost:9000"),
		ClickHouseUser:     stringOr(lookup, "ANALYTICS_CLICKHOUSE_USER", "default"),
		ClickHousePassword: stringOr(lookup, "ANALYTICS_CLICKHOUSE_PASSWORD", ""),
		ClickHouseDatabase: stringOr(lookup, "ANALYTICS_CLICKHOUSE_DATABASE", "procurement"),
	}

	var problems []error
	if len(cfg.AuthToken) < minAuthTokenLength {
		problems = append(problems, fmt.Errorf("ANALYTICS_AUTH_TOKEN must be at least %d characters", minAuthTokenLength))
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(stringOr(lookup, "ANALYTICS_LOG_LEVEL", "info"))); err != nil {
		problems = append(problems, fmt.Errorf("ANALYTICS_LOG_LEVEL: %w", err))
	}

	retention, err := strconv.Atoi(stringOr(lookup, "ANALYTICS_BUILD_RETENTION", "3"))
	if err != nil || retention < 1 {
		problems = append(problems, errors.New("ANALYTICS_BUILD_RETENTION must be a positive integer"))
	}
	cfg.BuildRetention = retention

	cfg.OpenBuildTTL, err = durationOr(lookup, "ANALYTICS_OPEN_BUILD_TTL", 72*time.Hour)
	if err != nil {
		problems = append(problems, err)
	}
	cfg.ShutdownTimeout, err = durationOr(lookup, "ANALYTICS_SHUTDOWN_TIMEOUT", 30*time.Second)
	if err != nil {
		problems = append(problems, err)
	}

	if len(problems) > 0 {
		return Config{}, fmt.Errorf("load config: %w", errors.Join(problems...))
	}
	return cfg, nil
}

// FromEnv loads the configuration from the process environment.
func FromEnv() (Config, error) {
	return Load(os.LookupEnv)
}

func stringOr(lookup func(string) (string, bool), key, fallback string) string {
	if value, ok := lookup(key); ok && value != "" {
		return value
	}
	return fallback
}

func durationOr(lookup func(string) (string, bool), key string, fallback time.Duration) (time.Duration, error) {
	value, ok := lookup(key)
	if !ok || value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 30s", key)
	}
	return parsed, nil
}
