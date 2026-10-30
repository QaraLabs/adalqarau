// Package argus composes the connection to Argus, the data service that
// computes and serves every indicator. The API cannot run without it.
package argus

import (
	"errors"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	argusadapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/argus"
)

// errNotConfigured reports a configuration without ARGUS_URL.
var errNotConfigured = errors.New("connect argus: ARGUS_URL is required")

// Connect returns the Argus client.
func Connect(cfg *config.Config) (*argusadapter.Client, error) {
	if cfg.Argus.Url == "" {
		return nil, errNotConfigured
	}
	client, err := argusadapter.NewClient(cfg.Argus.Url, cfg.Argus.AuthToken)
	if err != nil {
		return nil, fmt.Errorf("connect argus: %w", err)
	}
	return client, nil
}
