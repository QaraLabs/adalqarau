package dbpool

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultHealthCheckPeriod = time.Minute
)

type Options struct {
	MaxConns          int32
	MinConns          int32
	HealthCheckPeriod time.Duration
}

func ApplyEnv(config *pgxpool.Config, defaults Options) error {
	options, err := optionsFromEnv(defaults)
	if err != nil {
		return err
	}

	if options.MaxConns > 0 {
		config.MaxConns = options.MaxConns
	}
	if options.MinConns > 0 {
		config.MinConns = options.MinConns
	}
	if options.HealthCheckPeriod > 0 {
		config.HealthCheckPeriod = options.HealthCheckPeriod
	}

	return nil
}

func optionsFromEnv(defaults Options) (Options, error) {
	options := defaults
	if options.HealthCheckPeriod == 0 {
		options.HealthCheckPeriod = defaultHealthCheckPeriod
	}

	maxConns, err := int32FromEnv("DB_MAX_CONNS", options.MaxConns)
	if err != nil {
		return Options{}, err
	}
	minConns, err := int32FromEnv("DB_MIN_CONNS", options.MinConns)
	if err != nil {
		return Options{}, err
	}
	healthCheckPeriod, err := durationFromEnv(
		"DB_HEALTH_CHECK_PERIOD",
		options.HealthCheckPeriod,
	)
	if err != nil {
		return Options{}, err
	}

	options.MaxConns = maxConns
	options.MinConns = minConns
	options.HealthCheckPeriod = healthCheckPeriod

	return options, nil
}

func int32FromEnv(name string, fallback int32) (int32, error) {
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

func durationFromEnv(name string, fallback time.Duration) (time.Duration, error) {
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
