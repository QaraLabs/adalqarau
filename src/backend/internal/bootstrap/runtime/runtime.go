package runtime

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	apibootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/api"
	jobsbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/jobs"
	migratorbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/migrator"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

const shutdownTimeout = 40 * time.Second

type component struct {
	name     string
	required bool
	run      func(context.Context) error
}

type componentExit struct {
	component component
	err       error
}

// Run applies migrations, then runs every backend component in this process.
func Run(ctx context.Context) error {
	if err := migratorbootstrap.Run(ctx); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("migration gate: %w", err)
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	logger := logging.New(cfg.IsLocal())

	components := []component{
		{name: "api", required: true, run: func(ctx context.Context) error { return apibootstrap.Run(ctx, logger) }},
		{name: "jobs", required: true, run: func(ctx context.Context) error { return jobsbootstrap.Run(ctx, logger) }},
	}
	return runComponents(ctx, components)
}

func runComponents(ctx context.Context, components []component) error {
	componentCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	exits := make(chan componentExit, len(components))
	for _, current := range components {
		go func() {
			exits <- componentExit{component: current, err: current.run(componentCtx)}
		}()
	}

	remaining := len(components)
	var requiredErr error
	parentDone := ctx.Done()
	var shutdownDeadline <-chan time.Time
	for remaining > 0 {
		select {
		case <-parentDone:
			parentDone = nil
			cancel()
			shutdownDeadline = time.After(shutdownTimeout)
		case <-shutdownDeadline:
			if ctx.Err() != nil {
				return nil
			}
			return requiredErr
		case exit := <-exits:
			remaining--
			if ctx.Err() != nil {
				continue
			}
			if !exit.component.required {
				_, _ = fmt.Fprintf(
					os.Stderr,
					"adalqarau-runtime: optional component %s exited: %v\n",
					exit.component.name,
					exit.err,
				)
				continue
			}
			if requiredErr == nil {
				if exit.err == nil {
					exit.err = fmt.Errorf("stopped unexpectedly")
				}
				requiredErr = fmt.Errorf("component %s: %w", exit.component.name, exit.err)
				cancel()
				shutdownDeadline = time.After(shutdownTimeout)
			}
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return requiredErr
}
