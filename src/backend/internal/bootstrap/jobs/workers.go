package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cleanupexportobjects "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/cleanup_export_objects"
	collectenstruprices "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/collect_enstru_prices"
	compareowsjournalshadow "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/compare_ows_journal_shadow"
	activetenders "github.com/QaraLabs/adalqarau/src/backend/internal/service/active_tenders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/rnu"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

const (
	expiredCacheCleanupBatchSize = 5000
	sourceRequestTimeout         = 45 * time.Second

	defaultContractSyncMaxAge = 12 * time.Hour
	defaultAnalysisDeadline   = 8 * time.Hour
)

type occurrenceArgs interface {
	river.JobArgs
	occurrence() time.Time
}

// scheduledWorker runs a scheduled job's handler for the occurrence it was
// inserted for.
type scheduledWorker[T occurrenceArgs] struct {
	river.WorkerDefaults[T]

	job    scheduledJob
	alerts *alerter
	run    func(ctx context.Context, occurrence time.Time) error
}

func (w *scheduledWorker[T]) Timeout(*river.Job[T]) time.Duration { return jobTimeout(w.job.config) }

func (w *scheduledWorker[T]) NextRetry(job *river.Job[T]) time.Time {
	return time.Now().Add(retryBackoff(w.job.queue, job.Attempt))
}

func (w *scheduledWorker[T]) Work(ctx context.Context, job *river.Job[T]) error {
	if w.job.catchUp > 0 {
		done, err := occurrenceCompleted(ctx, river.ClientFromContext[pgx.Tx](ctx), job.Kind, job.Args.occurrence())
		if err != nil || done {
			return err
		}
	}
	return w.alerts.settle(ctx, job.Kind, w.run(ctx, job.Args.occurrence()))
}

// occurrenceCompleted reports whether a job of kind already completed the
// occurrence. A job with a catch-up window is inserted again whenever an
// engine starts or a new leader is elected, and uniqueness covers only active
// jobs, so that insert can repeat an occurrence that already ran.
func occurrenceCompleted(
	ctx context.Context,
	client *river.Client[pgx.Tx],
	kind string,
	occurrence time.Time,
) (bool, error) {
	completed, err := client.JobList(ctx, river.NewJobListParams().
		Kinds(kind).
		States(rivertype.JobStateCompleted).
		Where("(args->>'occurrence')::timestamptz = @occurrence", river.NamedArgs{"occurrence": occurrence}).
		First(1))
	if err != nil {
		return false, fmt.Errorf("list completed %s jobs: %w", kind, err)
	}
	return len(completed.Jobs) > 0, nil
}

func addScheduled[T occurrenceArgs](
	workers *river.Workers,
	deps *dependencies,
	run func(context.Context, time.Time) error,
) {
	var args T
	job, _ := findScheduledJob(deps.cfg, args.Kind())
	river.AddWorker(workers, &scheduledWorker[T]{job: job, alerts: deps.alerts, run: run})
}

func registerWorkers(workers *river.Workers, deps *dependencies) {
	cfg := deps.cfg
	addScheduled[NightlyAnalysisArgs](workers, deps, deps.startNightlyAnalysis)
	addScheduled[CollectEnstruPricesArgs](workers, deps, func(ctx context.Context, _ time.Time) error {
		return collectenstruprices.RunCollectEnstruPricesCron(ctx, deps.logger, cfg, deps.ingestQueries)
	})
	addScheduled[MonitorOperationsArgs](workers, deps, deps.monitorOperations)
	addScheduled[CleanupExpiredCacheArgs](workers, deps, deps.cleanupExpiredCache)
	addScheduled[CleanupExpiredExportsArgs](workers, deps, func(ctx context.Context, _ time.Time) error {
		return errors.Join(
			cleanupexportobjects.Run(ctx, deps.logger, cfg, deps.queries),
			deps.exports.reconcileObjects(ctx),
		)
	})
	addScheduled[SyncActiveTendersArgs](workers, deps, deps.syncActiveTenders)
	addScheduled[SyncRNURegistryArgs](workers, deps, deps.syncRNURegistry)
	addScheduled[CompareOWSJournalShadowArgs](workers, deps, func(ctx context.Context, _ time.Time) error {
		return compareowsjournalshadow.Run(ctx, deps.logger, cfg, deps.ingestQueries)
	})

	build, _ := findScheduledJob(cfg, KindBuildAnalytics)
	river.AddWorker(workers, &buildWorker{deps: deps, job: build})

	syncContracts, _ := findScheduledJob(cfg, KindSyncContracts)
	river.AddWorker(workers, &syncContractsWorker{deps: deps, job: syncContracts})
	river.AddWorker(workers, &syncArchivalWorker{deps: deps})
	river.AddWorker(workers, &syncTenderWorker{deps: deps})

	deps.exports.register(workers)
}

// startNightlyAnalysis inserts the steps of one night. The build waits for
// the reference prices when they are collected that night, so both are
// inserted together.
func (d *dependencies) startNightlyAnalysis(ctx context.Context, occurrence time.Time) error {
	var steps []river.InsertManyParams
	if collect, _ := findScheduledJob(d.cfg, KindCollectEnstruPrices); collect.config.IsEnabled() &&
		occurrence.In(d.location).Weekday() == time.Sunday {
		steps = append(steps, collect.insert(occurrence))
	}
	if build, _ := findScheduledJob(d.cfg, KindBuildAnalytics); build.config.IsEnabled() {
		params := build.insert(occurrence)
		params.Args = BuildAnalyticsArgs{ScheduledArgs: ScheduledArgs{occurrence}, Nightly: true}
		steps = append(steps, params)
	}
	if len(steps) == 0 {
		return nil
	}
	if _, err := river.ClientFromContext[pgx.Tx](ctx).InsertMany(ctx, steps); err != nil {
		return fmt.Errorf("insert nightly steps: %w", err)
	}
	d.logger.InfoContext(ctx, "Nightly analysis started", slog.Int("steps", len(steps)))
	return nil
}

// monitorOperations reports conditions that leave every job green while the
// product silently degrades: contract synchronization that stopped advancing
// and a nightly build still running into the working day. It also ends one
// itself: a published build that this release cannot read in full.
func (d *dependencies) monitorOperations(ctx context.Context, _ time.Time) error {
	job := d.cfg.Cron.Jobs.MonitorOperations
	client := river.ClientFromContext[pgx.Tx](ctx)
	var failures []error
	if err := d.replaceOutdatedBuild(ctx, client, d.analytics); err != nil {
		failures = append(failures, err)
	}

	maxAge := positiveDuration(job.ContractSyncMaxAge, defaultContractSyncMaxAge)
	lastSync, synced, err := d.lastContractSync(ctx, client)
	switch {
	case err != nil:
		failures = append(failures, err)
	case synced && time.Since(lastSync) > maxAge:
		failures = append(failures, d.alerts.raise(ctx, "contract_sync_stale", fmt.Sprintf(
			"Contract synchronization is stale: the last window finished %s ago (limit %s).",
			time.Since(lastSync).Round(time.Minute), maxAge)))
	}

	deadline := positiveDuration(job.AnalysisDeadline, defaultAnalysisDeadline)
	active, err := client.JobList(ctx, river.NewJobListParams().
		Kinds(KindBuildAnalytics, KindCollectEnstruPrices).
		States(activeStates...).
		First(100))
	if err != nil {
		failures = append(failures, fmt.Errorf("list nightly steps: %w", err))
	} else {
		for _, step := range active.Jobs {
			if age := time.Since(step.CreatedAt); age > deadline {
				failures = append(failures, d.alerts.raise(ctx, fmt.Sprintf("analysis_overdue:%d", step.ID), fmt.Sprintf(
					"Nightly step %s started %s ago and is still not finished (deadline %s).",
					step.Kind, age.Round(time.Minute), deadline)))
			}
		}
	}
	return errors.Join(failures...)
}

// layoutReader tells whether the published build has the layout of this
// release.
type layoutReader interface {
	PublishedBuildOutdated(ctx context.Context) (bool, error)
}

// replaceOutdatedBuild starts a build when the published one was computed by
// a release with another layout, instead of leaving the reads that need the
// new layout without an answer until the night.
//
// It does so once per engine start. A build that failed for good is not
// repeated every few minutes: its failure has been reported, and the nightly
// build or an administrator comes next.
func (d *dependencies) replaceOutdatedBuild(
	ctx context.Context,
	client *river.Client[pgx.Tx],
	layout layoutReader,
) error {
	build, _ := findScheduledJob(d.cfg, KindBuildAnalytics)
	if !build.config.IsEnabled() {
		return nil
	}
	outdated, err := layout.PublishedBuildOutdated(ctx)
	if err != nil || !outdated {
		return err
	}
	sinceStart, err := client.JobList(ctx, river.NewJobListParams().
		Kinds(KindBuildAnalytics).
		Where("created_at >= @started_at", river.NamedArgs{"started_at": d.startedAt}).
		First(1))
	if err != nil {
		return fmt.Errorf("list builds since the start: %w", err)
	}
	if len(sinceStart.Jobs) > 0 {
		return nil
	}
	params := build.insert(time.Now().UTC().Truncate(time.Second))
	inserted, err := client.Insert(ctx, params.Args, params.InsertOpts)
	if err != nil {
		return fmt.Errorf("insert a build to replace an outdated one: %w", err)
	}
	if !inserted.UniqueSkippedAsDuplicate {
		d.logger.InfoContext(ctx, "Analytics build started: the published one is of another release")
	}
	return nil
}

// lastContractSync returns when the last incremental window finished. It
// reports false when contracts were never synchronized, which is not stale.
func (d *dependencies) lastContractSync(ctx context.Context, client *river.Client[pgx.Tx]) (time.Time, bool, error) {
	finished, err := client.JobList(ctx, river.NewJobListParams().
		Kinds(KindSyncContracts).
		States(rivertype.JobStateCompleted).
		OrderBy(river.JobListOrderByFinalizedAt, river.SortOrderDesc).
		First(1))
	if err != nil {
		return time.Time{}, false, fmt.Errorf("list contract sync windows: %w", err)
	}
	if len(finished.Jobs) == 1 && finished.Jobs[0].FinalizedAt != nil {
		return *finished.Jobs[0].FinalizedAt, true, nil
	}
	// Completed windows are retained for a week. With none left, only a
	// watermark tells a stalled synchronization from one that never ran.
	watermark, err := d.queries.GetLastSyncTime(ctx, "contract")
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !watermark.Valid {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("get contract watermark: %w", err)
	}
	return watermark.Time, true, nil
}

func (d *dependencies) cleanupExpiredCache(ctx context.Context, _ time.Time) error {
	var total int64
	for {
		deleted, err := d.queries.DeleteExpiredCacheBatch(ctx, expiredCacheCleanupBatchSize)
		if err != nil {
			return fmt.Errorf("cleanup generic cache: %w", err)
		}
		total += deleted
		if deleted < expiredCacheCleanupBatchSize {
			break
		}
	}
	d.logger.InfoContext(ctx, "Expired cache cleanup completed", slog.Int64("generic_deleted", total))
	return nil
}

func (d *dependencies) syncRNURegistry(ctx context.Context, _ time.Time) error {
	count, err := rnu.NewService(d.analytics.RegisterReads(), d.ingestQueries).
		Sync(ctx, d.procurementSource(sourceRequestTimeout))
	if err != nil {
		return fmt.Errorf("sync RNU registry: %w", err)
	}
	d.logger.InfoContext(ctx, "RNU registry synchronized", slog.Int("entries", count))
	return nil
}

func (d *dependencies) syncActiveTenders(ctx context.Context, _ time.Time) error {
	service := activetenders.NewService(d.analytics.RegisterReads(), d.businessConfig(), d.ingestQueries)
	count, err := service.Sync(ctx, d.procurementSource(sourceRequestTimeout), time.Now())
	if err != nil {
		return fmt.Errorf("sync active tenders: %w", err)
	}
	d.logger.InfoContext(ctx, "Active tenders synchronized", slog.Int("tenders", count))
	return nil
}

func jobTimeout(jobConfig config.JobConfig) time.Duration {
	timeout, err := time.ParseDuration(jobConfig.GetTimeout())
	if err != nil || timeout <= 0 {
		return defaultJobTimeout
	}
	return timeout
}

// retryBackoff spaces attempts by queue. The procurement source's outages
// last minutes to hours, so its attempts are spread further apart than a
// failed local computation.
func retryBackoff(queue string, attempt int) time.Duration {
	attempt = max(attempt, 1)
	switch queue {
	case QueueIngest, QueueSync, QueueSyncTenders:
		switch attempt {
		case 1:
			return 5 * time.Minute
		case 2:
			return 15 * time.Minute
		default:
			return 30 * time.Minute
		}
	}
	const (
		base    = time.Minute
		maximum = 15 * time.Minute
	)
	if attempt >= 5 {
		return maximum
	}
	return min(base<<(attempt-1), maximum)
}

func positiveDuration(value string, fallback time.Duration) time.Duration {
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
