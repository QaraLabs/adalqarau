package registry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	scheduledrunrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	// NightlyAnalysisJob starts the nightly analysis pipeline.
	NightlyAnalysisJob = "nightly_analysis"

	defaultContractSyncMaxAge = 12 * time.Hour
	defaultAnalysisDeadline   = 8 * time.Hour
	// An unresolved condition is reported again after this long.
	alertRepeatInterval = 6 * time.Hour
)

type operationsQueries interface {
	postgreskv.Queries
	GetLastCompletedIncrementalContractSyncTime(context.Context) (pgtype.Timestamptz, error)
	VacuumSuspiciousContractScores(context.Context) error
	VacuumSuspiciousContractScoreHistory(context.Context) error
}

func operationsJobs(cfg *config.Config) []Job {
	return []Job{
		{
			Name:    NightlyAnalysisJob,
			Config:  cfg.Cron.Jobs.NightlyAnalysis,
			Handler: startNightlyAnalysis,
			Queue:   QueueMaintenance,
			// A start missed by a restart still fits before the morning.
			CatchUp: 5 * time.Hour,
		},
		{
			Name:    "maintain_analysis_tables",
			Config:  cfg.Cron.Jobs.MaintainAnalysisTables,
			Handler: maintainAnalysisTables,
			Queue:   QueueMaintenance,
			Nightly: &NightlyStep{After: []string{suspiciousContractsJob}},
		},
		{
			Name:    "monitor_operations",
			Config:  cfg.Cron.Jobs.MonitorOperations,
			Handler: monitorOperations,
			Queue:   QueueMaintenance,
		},
	}
}

// NightlySteps returns the enabled pipeline steps for a night that starts on
// the given weekday. A dependency on a step that is not part of the night is
// dropped, so the dependent step simply does not wait for it.
func NightlySteps(cfg *config.Config, weekday time.Weekday) []scheduledrunrepo.AnalysisStep {
	included := make(map[string]Job)
	order := make([]string, 0)
	for _, job := range All(cfg) {
		if job.Nightly == nil || !job.Config.IsEnabled() {
			continue
		}
		if job.Nightly.Weekday != nil && *job.Nightly.Weekday != weekday {
			continue
		}
		included[job.Name] = job
		order = append(order, job.Name)
	}
	steps := make([]scheduledrunrepo.AnalysisStep, 0, len(order))
	for _, name := range order {
		job := included[name]
		dependsOn := make([]string, 0, len(job.Nightly.After))
		for _, dependency := range job.Nightly.After {
			if _, ok := included[dependency]; ok {
				dependsOn = append(dependsOn, dependency)
			}
		}
		steps = append(steps, scheduledrunrepo.AnalysisStep{
			JobName:     name,
			MaxAttempts: max(job.Config.GetRetryAttempts(), 1),
			DependsOn:   dependsOn,
		})
	}
	return steps
}

func startNightlyAnalysis(ctx context.Context, cfg *config.Config, deps Dependencies) error {
	const op = "registry.startNightlyAnalysis"

	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		return fmt.Errorf("%s: load scheduler timezone: %w", op, err)
	}
	steps := NightlySteps(cfg, deps.ScheduledAt.In(location).Weekday())

	tx, err := deps.TxSource.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%s: begin: %w", op, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	created, err := scheduledrunrepo.New(deps.QueriesForTx(tx)).StartAnalysisRun(ctx, deps.ScheduledAt, steps)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit: %w", op, err)
	}
	logger.Info(ctx, "Nightly analysis started",
		slog.Bool("created", created),
		slog.Int("steps", len(steps)))
	return nil
}

func maintainAnalysisTables(ctx context.Context, _ *config.Config, deps Dependencies) error {
	// Scoring rewrites these tables every night; autovacuum falls behind and
	// daytime reads then pay for the dead rows.
	if err := deps.Queries.VacuumSuspiciousContractScores(ctx); err != nil {
		return fmt.Errorf("vacuum suspicious contract scores: %w", err)
	}
	if err := deps.Queries.VacuumSuspiciousContractScoreHistory(ctx); err != nil {
		return fmt.Errorf("vacuum suspicious contract score history: %w", err)
	}
	return nil
}

// monitorOperations reports conditions that leave every job green while the
// product silently degrades: ingestion that stopped advancing and an analysis
// pipeline still running into the working day.
func monitorOperations(ctx context.Context, cfg *config.Config, deps Dependencies) error {
	job := cfg.Cron.Jobs.MonitorOperations
	alerts := postgreskv.NewClient(deps.Queries)
	var failures []error

	maxAge := positiveDuration(job.ContractSyncMaxAge, defaultContractSyncMaxAge)
	lastSync, err := deps.Queries.GetLastCompletedIncrementalContractSyncTime(ctx)
	switch {
	case err != nil:
		failures = append(failures, fmt.Errorf("read last contract sync: %w", err))
	case lastSync.Valid && time.Since(lastSync.Time) > maxAge:
		failures = append(failures, RaiseAlert(ctx, deps.Notifier, alerts, "contract_sync_stale", fmt.Sprintf(
			"Contract synchronization is stale: the last completed incremental run finished %s ago (limit %s).",
			time.Since(lastSync.Time).Round(time.Minute), maxAge,
		)))
	}

	deadline := positiveDuration(job.AnalysisDeadline, defaultAnalysisDeadline)
	run, overdue, err := scheduledrunrepo.New(deps.Queries).OverdueAnalysisRun(ctx, deadline)
	switch {
	case err != nil:
		failures = append(failures, err)
	case overdue:
		failures = append(failures, RaiseAlert(ctx, deps.Notifier, alerts,
			fmt.Sprintf("analysis_overdue:%d", run.ID), fmt.Sprintf(
				"Nightly analysis started %s ago and is still running (deadline %s).",
				time.Since(run.CreatedAt).Round(time.Minute), deadline,
			)))
	}
	return errors.Join(failures...)
}

// RaiseAlert sends an alert once per repeat interval for the same condition.
func RaiseAlert(
	ctx context.Context,
	notifier Notifier,
	alerts *postgreskv.Client,
	key string,
	text string,
) error {
	storeKey := "ops_alert:" + key
	sent, err := alerts.Get(ctx, storeKey)
	if err != nil {
		return fmt.Errorf("read alert state: %w", err)
	}
	if sent != "" {
		return nil
	}
	logger.Warn(ctx, "Operational alert", slog.String("alert", key), slog.String("text", text))
	if notifier != nil {
		if err = notifier.Notify(ctx, text); err != nil {
			return fmt.Errorf("send alert %s: %w", key, err)
		}
	}
	if err = alerts.Set(ctx, storeKey, time.Now().UTC().Format(time.RFC3339), alertRepeatInterval); err != nil {
		return fmt.Errorf("store alert state: %w", err)
	}
	return nil
}

func positiveDuration(value string, fallback time.Duration) time.Duration {
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
