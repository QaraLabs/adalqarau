package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClickHouseSettings(t *testing.T) {
	cfg := Config{Clickhouse: ConfigClickhouse{
		PilotEnabled: "true",
		Endpoint:     "https://clickhouse.example.test:8443",
		Database:     "analytics",
		User:         "reader",
		Password:     "secret",
		QueryTimeout: "5s",
	}}

	settings, err := cfg.ClickHouseSettings()
	require.NoError(t, err)
	require.Equal(t, ClickHouseSettings{
		Endpoint:     "https://clickhouse.example.test:8443",
		Database:     "analytics",
		User:         "reader",
		Password:     "secret",
		QueryTimeout: 5 * time.Second,
	}, settings)
}

func TestClickHouseSettingsDisabled(t *testing.T) {
	settings, err := (Config{}).ClickHouseSettings()
	require.NoError(t, err)
	require.Empty(t, settings)
}

func TestClickHouseSettingsRejectsInvalidValues(t *testing.T) {
	cfg := Config{Clickhouse: ConfigClickhouse{PilotEnabled: "true", Endpoint: "postgres:5432", Database: "analytics"}}
	_, err := cfg.ClickHouseSettings()
	require.ErrorContains(t, err, "clickhouse.endpoint")

	cfg.Clickhouse.Endpoint = "http://clickhouse:8123"
	cfg.Clickhouse.QueryTimeout = "0s"
	_, err = cfg.ClickHouseSettings()
	require.ErrorContains(t, err, "clickhouse.query_timeout")

	cfg.Clickhouse.Endpoint = "http://reader:secret@clickhouse:8123?readonly=0"
	cfg.Clickhouse.QueryTimeout = "1s"
	_, err = cfg.ClickHouseSettings()
	require.ErrorContains(t, err, "clickhouse.endpoint")
}
