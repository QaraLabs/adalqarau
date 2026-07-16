package cronrunner

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronprocess"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/e2elifecycle"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

func Main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "cron-runner: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var listJobs bool
	flag.BoolVar(&listJobs, "list", false, "list available cron jobs")
	flag.Parse()

	ctx := context.Background()
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	ctx = logger.InitLogger(ctx, cfg.IsLocal())

	if listJobs {
		_, _ = fmt.Fprintln(os.Stdout, strings.Join(cronjobs.Names(cfg), "\n"))
		return nil
	}

	if flag.NArg() != 1 {
		return fmt.Errorf("usage: adalqarau-cron-runner [-list] <job-name>")
	}

	job, err := cronjobs.Find(cfg, flag.Arg(0))
	if err != nil {
		return fmt.Errorf("%w; available jobs: %s", err, strings.Join(cronjobs.Names(cfg), ", "))
	}

	pool, err := cronprocess.OpenDatabase(ctx, cfg)
	if err != nil {
		return fmt.Errorf("setup database: %w", err)
	}
	defer pool.Close()
	e2eLifecyclePool, err := e2elifecycle.OpenConfiguredPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("setup E2E lifecycle database: %w", err)
	}
	if e2eLifecyclePool != nil {
		defer e2eLifecyclePool.Close()
	}

	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	deps, lockManager := cronprocess.Dependencies(pool, e2eLifecyclePool)
	lock, acquired, err := lockManager.TryAcquireJobLock(runCtx, job.Name)
	if err != nil {
		return fmt.Errorf("acquire cron lock: %w", err)
	}
	if !acquired {
		return fmt.Errorf("cron job %q is already running", job.Name)
	}
	defer func() {
		if releaseErr := lock.Release(context.Background()); releaseErr != nil {
			logger.Error(context.Background(), "Cron job lock release failed",
				slog.String("job", job.Name),
				logger.WithError(releaseErr))
		}
	}()

	timeout := cronprocess.JobTimeout(job.Config)
	jobCtx, cancel := context.WithTimeout(runCtx, timeout)
	defer cancel()

	start := time.Now()
	logger.Info(ctx, "Manual cron job started",
		slog.String("job", job.Name),
		slog.String("timeout", timeout.String()))
	if err = job.Handler(jobCtx, cfg, deps); err != nil {
		return fmt.Errorf("run cron job %s: %w", job.Name, err)
	}

	logger.Info(ctx, "Manual cron job completed",
		slog.String("job", job.Name),
		slog.String("duration", time.Since(start).String()))
	return nil
}
