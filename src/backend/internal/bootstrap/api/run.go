package api

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

// Run composes and serves the API until the context is canceled.
func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := InitializeApp()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	pool, err := SetupDatabase(ctx, *cfg)
	if err != nil {
		return fmt.Errorf("setup database: %w", err)
	}
	defer pool.Close()

	deps, err := SetupDependencies(ctx, logger, *cfg, pool, db.New(pool))
	if err != nil {
		return fmt.Errorf("setup dependencies: %w", err)
	}

	connectServer, serveErrors, err := SetupConnectServer(ctx, logger, deps)
	if err != nil {
		return fmt.Errorf("setup Connect server: %w", err)
	}
	if err = ShutdownConnectServer(ctx, logger, connectServer, serveErrors, pool); err != nil {
		return fmt.Errorf("serve Connect API: %w", err)
	}
	return nil
}
