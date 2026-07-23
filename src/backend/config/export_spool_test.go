package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestExportSpoolSettings(t *testing.T) {
	cfg := Config{Exports: ConfigExports{Spool: ConfigExportsSpool{
		Directory:         "/spool",
		PerExportMaxBytes: "100",
		GlobalMaxBytes:    "200",
		MinFreeBytes:      "50",
		MaxConcurrent:     "2",
	}}}

	settings, err := cfg.ExportSpoolSettings()
	require.NoError(t, err)
	require.Equal(t, ExportSpoolSettings{
		Directory:         "/spool",
		PerExportMaxBytes: 100,
		GlobalMaxBytes:    200,
		MinFreeBytes:      50,
		MaxConcurrent:     2,
	}, settings)
}

func TestAllIndicatorsSnapshotDeadline(t *testing.T) {
	cfg := Config{Exports: ConfigExports{AllIndicatorsSnapshotDeadline: "90s"}}
	deadline, err := cfg.AllIndicatorsSnapshotDeadline()
	require.NoError(t, err)
	require.Equal(t, 90*time.Second, deadline)

	cfg.Exports.AllIndicatorsSnapshotDeadline = "0s"
	_, err = cfg.AllIndicatorsSnapshotDeadline()
	require.ErrorContains(t, err, "all_indicators_snapshot_deadline")
}

func TestExportSpoolSettingsRejectsInvalidValues(t *testing.T) {
	cfg := Config{Exports: ConfigExports{Spool: ConfigExportsSpool{PerExportMaxBytes: "invalid"}}}
	_, err := cfg.ExportSpoolSettings()
	require.ErrorContains(t, err, "per_export_max_bytes")
}
