package config

import (
	"fmt"
	"strconv"
	"time"
)

type ExportSpoolSettings struct {
	Directory         string
	PerExportMaxBytes int64
	GlobalMaxBytes    int64
	MinFreeBytes      int64
	MaxConcurrent     int
}

func (c Config) ObjectStorageStagingLifecycleDays() (int32, error) {
	days, err := strconv.ParseInt(c.ObjectStorage.StagingLifecycleDays, 10, 32)
	if err != nil || days <= 0 {
		return 0, fmt.Errorf("parse object_storage.staging_lifecycle_days: must be a positive integer")
	}
	return int32(days), nil
}

func (c Config) AllIndicatorsSnapshotDeadline() (time.Duration, error) {
	deadline, err := time.ParseDuration(c.Exports.AllIndicatorsSnapshotDeadline)
	if err != nil || deadline <= 0 {
		return 0, fmt.Errorf("parse exports.all_indicators_snapshot_deadline: must be a positive duration")
	}
	return deadline, nil
}

func (c Config) ExportSpoolSettings() (ExportSpoolSettings, error) {
	parseInt64 := func(name, value string) (int64, error) {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parse %s: %w", name, err)
		}
		return parsed, nil
	}
	perExport, err := parseInt64("exports.spool.per_export_max_bytes", c.Exports.Spool.PerExportMaxBytes)
	if err != nil {
		return ExportSpoolSettings{}, err
	}
	global, err := parseInt64("exports.spool.global_max_bytes", c.Exports.Spool.GlobalMaxBytes)
	if err != nil {
		return ExportSpoolSettings{}, err
	}
	minFree, err := parseInt64("exports.spool.min_free_bytes", c.Exports.Spool.MinFreeBytes)
	if err != nil {
		return ExportSpoolSettings{}, err
	}
	maxConcurrent, err := strconv.Atoi(c.Exports.Spool.MaxConcurrent)
	if err != nil {
		return ExportSpoolSettings{}, fmt.Errorf("parse exports.spool.max_concurrent: %w", err)
	}
	return ExportSpoolSettings{
		Directory:         c.Exports.Spool.Directory,
		PerExportMaxBytes: perExport,
		GlobalMaxBytes:    global,
		MinFreeBytes:      minFree,
		MaxConcurrent:     maxConcurrent,
	}, nil
}
