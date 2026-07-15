package config

import (
	"net"
	"net/url"
)

// DatabaseDSN builds the PostgreSQL connection string used by infrastructure and API roots.
func DatabaseDSN(cfg Config) string {
	values := url.Values{}
	values.Set("sslmode", "disable")

	return (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.Database.User, cfg.Database.Password),
		Host:     net.JoinHostPort(cfg.Database.Host, cfg.Database.Port),
		Path:     "/" + cfg.Database.DbName,
		RawQuery: values.Encode(),
	}).String()
}
