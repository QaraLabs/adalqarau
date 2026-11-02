package api

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

// Run composes and serves the API until the context is canceled.
func Run(ctx context.Context) error {
	cfg, err := InitializeApp()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	ctx = logger.InitLogger(ctx, cfg.IsLocal())
	pool, err := SetupDatabase(ctx, *cfg)
	if err != nil {
		return fmt.Errorf("setup database: %w", err)
	}
	defer pool.Close()

	deps, err := SetupDependencies(ctx, *cfg, pool, db.New(pool))
	if err != nil {
		return fmt.Errorf("setup dependencies: %w", err)
	}

	connectServer, serveErrors, err := SetupConnectServer(ctx, deps)
	if err != nil {
		return fmt.Errorf("setup Connect server: %w", err)
	}
	if err = ShutdownConnectServer(ctx, connectServer, serveErrors, deps); err != nil {
		return fmt.Errorf("serve Connect API: %w", err)
	}
	return nil
}
