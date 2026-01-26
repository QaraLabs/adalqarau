package main

import (
	"context"

	"github.com/DACA-Project/daca-api/cmd/cronjobs/internal"
	"github.com/DACA-Project/daca-api/internal/tools/logger"
)

func main() {
	ctx := context.Background()
	cfg := internal.InitializeApp()

	ctx = logger.InitLogger(ctx, cfg.IsLocal())

	deps := internal.SetupDependencies(ctx, cfg)
	defer deps.Cancel()

	deps.Scheduler.RegisterAndScheduleJobs()
	deps.Scheduler.Start()

	internal.WaitForShutdown(deps)
}
