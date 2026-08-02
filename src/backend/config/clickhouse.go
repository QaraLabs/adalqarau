package config

import (
	"fmt"
	"net/url"
	"strconv"
	"time"
)

const defaultClickHouseQueryTimeout = 3 * time.Second

type ClickHouseSettings struct {
	Endpoint     string
	Database     string
	User         string
	Password     string
	QueryTimeout time.Duration
}

func (c Config) ClickHouseSettings() (ClickHouseSettings, error) {
	enabled := false
	var err error
	if c.Clickhouse.PilotEnabled != "" {
		enabled, err = strconv.ParseBool(c.Clickhouse.PilotEnabled)
		if err != nil {
			return ClickHouseSettings{}, fmt.Errorf("parse clickhouse.pilot_enabled: %w", err)
		}
	}
	if !enabled {
		return ClickHouseSettings{}, nil
	}

	endpoint, err := url.ParseRequestURI(c.Clickhouse.Endpoint)
	if err != nil || endpoint.Host == "" || endpoint.User != nil || endpoint.RawQuery != "" ||
		endpoint.Fragment != "" ||
		(endpoint.Scheme != "http" && endpoint.Scheme != "https") {
		return ClickHouseSettings{}, fmt.Errorf(
			"parse clickhouse.endpoint: must be an absolute HTTP(S) URL",
		)
	}
	if c.Clickhouse.Database == "" {
		return ClickHouseSettings{}, fmt.Errorf("clickhouse.database is required when enabled")
	}

	timeout := defaultClickHouseQueryTimeout
	if c.Clickhouse.QueryTimeout != "" {
		timeout, err = time.ParseDuration(c.Clickhouse.QueryTimeout)
		if err != nil || timeout <= 0 {
			return ClickHouseSettings{}, fmt.Errorf(
				"parse clickhouse.query_timeout: must be a positive duration",
			)
		}
	}

	return ClickHouseSettings{
		Endpoint:     endpoint.String(),
		Database:     c.Clickhouse.Database,
		User:         c.Clickhouse.User,
		Password:     c.Clickhouse.Password,
		QueryTimeout: timeout,
	}, nil
}
