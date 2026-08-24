package runtime

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	apibootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/api"
	cronbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronscheduler"
	migratorbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/migrator"
	syncbootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/syncworker"
	telegrambootstrap "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/telegrambot"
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

	components := []component{
		{name: "api", required: true, run: apibootstrap.Run},
		{name: "cron", required: true, run: cronbootstrap.Run},
		{name: "sync-worker", required: true, run: syncbootstrap.Run},
		{
			name:     "telegram-bot",
			required: envBoolDefault("TELEGRAM_BOT_REQUIRED", true),
			run:      telegrambootstrap.Run,
		},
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

func envBoolDefault(name string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
