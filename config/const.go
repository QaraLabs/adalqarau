package config

import "time"

const (
	DefaultCronTimeout           = 10 * time.Minute
	FrequentCobiddersCronTimeout = 60 * time.Minute // Heavy SQL for triples/quadruples
)

const (
	HTTPServerReadHeaderTimeout = 10 * time.Second
	HTTPServerReadTimeout       = 30 * time.Second
	HTTPServerWriteTimeout      = 30 * time.Second
	HTTPServerIdleTimeout       = 120 * time.Second
)
