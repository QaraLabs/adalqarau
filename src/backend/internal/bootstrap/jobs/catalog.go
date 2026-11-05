package jobs

import (
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/riverqueue/river"
)

// scheduledJob is a job that runs on its own cron expression or as a step of
// the nightly analysis. Administrators can also run it on demand.
type scheduledJob struct {
	kind   string
	config config.JobConfig
	queue  string
	// catchUp bounds how late an occurrence missed while no engine was
	// running may still run when the engine starts. Zero means a missed
	// occurrence waits for the next one.
	catchUp time.Duration
	// nightlyStep marks a step of the nightly analysis: it has no expression
	// of its own and is inserted by nightly_analysis.
	nightlyStep bool
	args        func(occurrence time.Time) river.JobArgs
}

func (j scheduledJob) insert(occurrence time.Time) river.InsertManyParams {
	return river.InsertManyParams{
		Args:       j.args(occurrence),
		InsertOpts: scheduledInsertOpts(j.queue, j.config.GetRetryAttempts()),
	}
}

func scheduledJobs(cfg *config.Config) []scheduledJob {
	jobs := cfg.Cron.Jobs
	return []scheduledJob{
		{
			kind: KindNightlyAnalysis, config: jobs.NightlyAnalysis, queue: QueueMaintenance,
			// A start missed by a restart still fits before the morning.
			catchUp: 5 * time.Hour,
			args:    func(at time.Time) river.JobArgs { return NightlyAnalysisArgs{ScheduledArgs{at}} },
		},
		{
			kind: KindBuildAnalytics, config: jobs.BuildAnalytics, queue: QueueAnalysis, nightlyStep: true,
			args: func(at time.Time) river.JobArgs { return BuildAnalyticsArgs{ScheduledArgs: ScheduledArgs{at}} },
		},
		{
			kind: KindCollectEnstruPrices, config: jobs.CollectEnstruPrices, queue: QueueIngest, nightlyStep: true,
			args: func(at time.Time) river.JobArgs { return CollectEnstruPricesArgs{ScheduledArgs{at}} },
		},
		{
			kind: KindMonitorOperations, config: jobs.MonitorOperations, queue: QueueMaintenance,
			args: func(at time.Time) river.JobArgs { return MonitorOperationsArgs{ScheduledArgs{at}} },
		},
		{
			kind: KindCleanupExpiredCache, config: jobs.CleanupExpiredCache, queue: QueueMaintenance,
			args: func(at time.Time) river.JobArgs { return CleanupExpiredCacheArgs{ScheduledArgs{at}} },
		},
		{
			kind: KindCleanupExpiredExports, config: jobs.CleanupExpiredExports, queue: QueueMaintenance,
			args: func(at time.Time) river.JobArgs { return CleanupExpiredExportsArgs{ScheduledArgs{at}} },
		},
		{
			kind: KindSyncContracts, config: jobs.SyncContracts, queue: QueueSync, catchUp: 50 * time.Minute,
			args: func(at time.Time) river.JobArgs { return SyncContractsArgs{ScheduledArgs{at}} },
		},
		{
			kind: KindSyncActiveTenders, config: jobs.SyncActiveTenders, queue: QueueIngest, catchUp: 50 * time.Minute,
			args: func(at time.Time) river.JobArgs { return SyncActiveTendersArgs{ScheduledArgs{at}} },
		},
		{
			kind: KindSyncRNURegistry, config: jobs.SyncRnuRegistry, queue: QueueIngest, catchUp: 6 * time.Hour,
			args: func(at time.Time) river.JobArgs { return SyncRNURegistryArgs{ScheduledArgs{at}} },
		},
		{
			kind: KindCompareOWSJournalShadow, config: jobs.CompareOwsJournalShadow, queue: QueueIngest, catchUp: 6 * time.Hour,
			args: func(at time.Time) river.JobArgs { return CompareOWSJournalShadowArgs{ScheduledArgs{at}} },
		},
	}
}

func findScheduledJob(cfg *config.Config, kind string) (scheduledJob, bool) {
	for _, job := range scheduledJobs(cfg) {
		if job.kind == kind {
			return job, true
		}
	}
	return scheduledJob{}, false
}

// periodicJobs turns every enabled job with an expression into a River
// periodic job. Nightly steps have none: nightly_analysis inserts them.
func periodicJobs(cfg *config.Config, location *time.Location) ([]*river.PeriodicJob, error) {
	var periodic []*river.PeriodicJob
	for _, job := range scheduledJobs(cfg) {
		if job.nightlyStep || !job.config.IsEnabled() || job.config.GetSchedule() == "" {
			continue
		}
		schedule, err := parseSchedule(job.config.GetSchedule(), location)
		if err != nil {
			return nil, fmt.Errorf("schedule of %s: %w", job.kind, err)
		}
		periodic = append(periodic, river.NewPeriodicJob(
			schedule,
			func() (river.JobArgs, *river.InsertOpts) {
				occurrence, ok := dueOccurrence(schedule, time.Now(), job.catchUp)
				if !ok {
					return nil, nil
				}
				params := job.insert(occurrence)
				return params.Args, params.InsertOpts
			},
			&river.PeriodicJobOpts{ID: job.kind, RunOnStart: job.catchUp > 0},
		))
	}
	return periodic, nil
}
