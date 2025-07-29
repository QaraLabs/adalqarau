package config

import "time"

const (
	DefaultCronTimeout = 10 * time.Minute
	ShortCronTimeout   = 30 * time.Second
)

const (
	HTTPServerReadHeaderTimeout = 10 * time.Second
	HTTPServerReadTimeout       = 30 * time.Second
	HTTPServerWriteTimeout      = 30 * time.Second
	HTTPServerIdleTimeout       = 120 * time.Second
)
