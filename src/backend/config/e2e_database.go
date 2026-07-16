package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const (
	minE2ELifecycleMaxConns = 4
	maxE2ELifecycleMaxConns = 64
)

type E2ELifecycleDatabaseSettings struct {
	DSN      string
	MaxConns int32
}

func E2ELifecycleDatabaseSettingsFromEnv(
	enabled bool,
) (E2ELifecycleDatabaseSettings, error) {
	if !enabled {
		return E2ELifecycleDatabaseSettings{}, nil
	}
	dsn := strings.TrimSpace(os.Getenv("E2E_LIFECYCLE_DATABASE_URL"))
	parsed, err := url.Parse(dsn)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") ||
		parsed.Host == "" || parsed.User == nil || strings.TrimSpace(parsed.Path) == "" {
		return E2ELifecycleDatabaseSettings{}, fmt.Errorf(
			"E2E_LIFECYCLE_DATABASE_URL must be a direct PostgreSQL connection URL",
		)
	}

	maxConns := int64(8)
	if raw := strings.TrimSpace(os.Getenv("E2E_LIFECYCLE_DB_MAX_CONNS")); raw != "" {
		maxConns, err = strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return E2ELifecycleDatabaseSettings{}, fmt.Errorf(
				"E2E_LIFECYCLE_DB_MAX_CONNS must be an integer",
			)
		}
	}
	if maxConns < minE2ELifecycleMaxConns || maxConns > maxE2ELifecycleMaxConns {
		return E2ELifecycleDatabaseSettings{}, fmt.Errorf(
			"E2E_LIFECYCLE_DB_MAX_CONNS must be between %d and %d",
			minE2ELifecycleMaxConns,
			maxE2ELifecycleMaxConns,
		)
	}
	return E2ELifecycleDatabaseSettings{DSN: dsn, MaxConns: int32(maxConns)}, nil
}
