package postgres

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultHealthCheckPeriod = time.Minute

func applyPoolEnvironment(poolConfig *pgxpool.Config, profile Profile) error {
	maxConnsName := componentEnvName(profile.EnvironmentPrefix, "DB_MAX_CONNS")
	maxConns, err := poolInt32FromEnv(maxConnsName, profile.MaxConns)
	if err != nil {
		return err
	}
	minConns, err := poolInt32FromEnv("DB_MIN_CONNS", 0)
	if err != nil {
		return err
	}
	healthCheckPeriod := profile.HealthCheckPeriod
	if healthCheckPeriod == 0 {
		healthCheckPeriod = defaultHealthCheckPeriod
	}
	healthCheckPeriod, err = poolDurationFromEnv(
		"DB_HEALTH_CHECK_PERIOD",
		healthCheckPeriod,
	)
	if err != nil {
		return err
	}

	if maxConns > 0 {
		poolConfig.MaxConns = maxConns
	}
	if minConns > 0 {
		poolConfig.MinConns = minConns
	}
	if healthCheckPeriod > 0 {
		poolConfig.HealthCheckPeriod = healthCheckPeriod
	}
	return nil
}

func componentEnv(prefix, name string) string {
	return strings.TrimSpace(os.Getenv(componentEnvName(prefix, name)))
}

func componentEnvName(prefix, name string) string {
	componentName := strings.TrimSpace(prefix) + "_" + name
	if prefix != "" && strings.TrimSpace(os.Getenv(componentName)) != "" {
		return componentName
	}
	return name
}

func poolInt32FromEnv(name string, fallback int32) (int32, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	if parsed < 0 {
		return 0, fmt.Errorf("%s must be >= 0", name)
	}
	return int32(parsed), nil
}

func poolDurationFromEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	if parsed < 0 {
		return 0, fmt.Errorf("%s must be >= 0", name)
	}
	return parsed, nil
}
