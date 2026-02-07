package config

import "time"

const (
	// MaxCronJobTimeout is the maximum time any cron job is allowed to run.
	// Jobs have expected run times of 10-15 minutes, but can run up to 1 hour.
	MaxCronJobTimeout = 60 * time.Minute
)

const (
	HTTPServerReadHeaderTimeout = 10 * time.Second
	HTTPServerReadTimeout       = 30 * time.Second
	HTTPServerWriteTimeout      = 30 * time.Second
	HTTPServerIdleTimeout       = 120 * time.Second
)
