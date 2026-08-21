package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	bootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronscheduler"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := bootstrap.Run(ctx)
	stop()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "adalqarau-cron-scheduler: %v\n", err)
		os.Exit(1)
	}
}
