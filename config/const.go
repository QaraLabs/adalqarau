package config

import "time"

const (
	DefaultCronTimeout           = 10 * time.Minute
	FrequentCobiddersCronTimeout = 60 * time.Minute // Heavy SQL for triples/quadruples
	ProcessPairsCronTimeout      = 15 * time.Minute // Heavy SQL for customer-supplier pairs aggregation
)

const (
	HTTPServerReadHeaderTimeout = 10 * time.Second
	HTTPServerReadTimeout       = 30 * time.Second
	HTTPServerWriteTimeout      = 30 * time.Second
	HTTPServerIdleTimeout       = 120 * time.Second
)
