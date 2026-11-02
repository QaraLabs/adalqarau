// Package analytics composes the connection to the analytics service, which
// computes and serves every indicator. The API cannot run without it.
package analytics

import (
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	analyticsadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/analytics"
)

// errNotConfigured reports a configuration without ANALYTICS_URL.
var errNotConfigured = errors.New("connect analytics: ANALYTICS_URL is required")

// Connect returns the analytics client.
func Connect(cfg *config.Config) (*analyticsadapter.Client, error) {
	if cfg.Analytics.Url == "" {
		return nil, errNotConfigured
	}
	client, err := analyticsadapter.NewClient(cfg.Analytics.Url, cfg.Analytics.AuthToken)
	if err != nil {
		return nil, fmt.Errorf("connect analytics: %w", err)
	}
	return client, nil
}
