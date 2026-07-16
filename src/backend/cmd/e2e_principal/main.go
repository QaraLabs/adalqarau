package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/e2eprincipal"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	queriesForTx := func(tx pgx.Tx) e2eprincipal.Queries { return db.New(tx) }
	if err := e2eprincipal.Run(ctx, os.Args[1:], os.Stdin, os.Stdout, queriesForTx); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "adalqarau-e2e-principal: %v\n", err)
		return 1
	}
	return 0
}
