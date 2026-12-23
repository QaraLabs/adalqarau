package jobs

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
)

// integrationDSN names a PostgreSQL database with every migration applied,
// River's included.
const integrationDSN = "ADALQARAU_JOB_ENGINE_INTEGRATION_DSN"

type idleWorker struct {
	river.WorkerDefaults[SyncTenderParticipantsArgs]
}

func (idleWorker) Work(context.Context, *river.Job[SyncTenderParticipantsArgs]) error { return nil }

// layoutStub answers whether the published build is outdated.
type layoutStub bool

func (s layoutStub) PublishedBuildOutdated(context.Context) (bool, error) { return bool(s), nil }

func TestControlOnPostgres(t *testing.T) {
	dsn := os.Getenv(integrationDSN)
	if dsn == "" {
		t.Skip(integrationDSN + " is not set")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()
	_, err = pool.Exec(ctx, "DELETE FROM river.river_job; DELETE FROM river.river_queue")
	require.NoError(t, err, "are all migrations applied?")

	cfg := repositoryConfig(t)
	cfg.Cron.Jobs.CompareOwsJournalShadow.Enabled = false
	control, err := NewControl(pool, cfg)
	require.NoError(t, err)

	t.Run("a scheduled job runs once at a time", func(t *testing.T) {
		first, runErr := control.RunScheduledJob(ctx, KindCleanupExpiredCache)
		require.NoError(t, runErr)
		second, runErr := control.RunScheduledJob(ctx, KindCleanupExpiredCache)
		require.NoError(t, runErr)
		assert.Equal(t, first.ID, second.ID)
		assert.Equal(t, QueueMaintenance, first.Queue)

		_, runErr = control.RunScheduledJob(ctx, KindCompareOWSJournalShadow)
		require.ErrorIs(t, runErr, adminmodel.ErrNotFound)

		scheduled, listErr := control.ScheduledJobs(ctx)
		require.NoError(t, listErr)
		for _, job := range scheduled {
			if job.JobName == KindCleanupExpiredCache {
				require.NotNil(t, job.LastRun)
				assert.Equal(t, first.ID, job.LastRun.ID)
				assert.NotNil(t, job.NextRunAt)
			}
			if job.JobName == KindBuildAnalytics {
				// A nightly step runs when the night starts.
				assert.Equal(t, cfg.Cron.Jobs.NightlyAnalysis.Schedule, job.Schedule)
			}
		}
	})

	t.Run("jobs are listed newest first, a page at a time", func(t *testing.T) {
		tx, txErr := pool.Begin(ctx)
		require.NoError(t, txErr)
		require.NoError(t, control.EnqueueUnloadTx(ctx, tx, 41))
		require.NoError(t, tx.Commit(ctx))

		page, listErr := control.ListJobs(ctx, adminmodel.JobsFilter{Limit: 2})
		require.NoError(t, listErr)
		require.Len(t, page.Jobs, 2)
		assert.Equal(t, KindNotifyUnloadCreated, page.Jobs[0].Kind)
		assert.Equal(t, KindExportUnload, page.Jobs[1].Kind)
		assert.JSONEq(t, `{"unload_id":41}`, page.Jobs[1].Args)
		require.NotEmpty(t, page.NextCursor)

		next, listErr := control.ListJobs(ctx, adminmodel.JobsFilter{Limit: 2, Cursor: page.NextCursor})
		require.NoError(t, listErr)
		require.Len(t, next.Jobs, 1)
		assert.Equal(t, KindCleanupExpiredCache, next.Jobs[0].Kind)
		assert.Empty(t, next.NextCursor)

		_, listErr = control.ListJobs(ctx, adminmodel.JobsFilter{Cursor: "not-a-cursor"})
		require.ErrorIs(t, listErr, adminmodel.ErrInvalidCursor)
	})

	t.Run("a cancelled job can be retried", func(t *testing.T) {
		page, listErr := control.ListJobs(ctx, adminmodel.JobsFilter{Kind: KindExportUnload})
		require.NoError(t, listErr)
		require.Len(t, page.Jobs, 1)
		client, clientErr := river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: RiverSchema})
		require.NoError(t, clientErr)
		_, cancelErr := client.JobCancel(ctx, page.Jobs[0].ID)
		require.NoError(t, cancelErr)

		retried, retryErr := control.RetryJob(ctx, page.Jobs[0].ID)
		require.NoError(t, retryErr)
		assert.Equal(t, adminmodel.JobStateAvailable, retried.State)

		_, retryErr = control.RetryJob(ctx, 1<<60)
		require.ErrorIs(t, retryErr, adminmodel.ErrNotFound)
	})

	t.Run("a completed occurrence is not run again", func(t *testing.T) {
		occurrence := time.Date(2026, 11, 4, 18, 0, 0, 0, time.UTC)
		inserted, insertErr := control.client.Insert(ctx, NightlyAnalysisArgs{ScheduledArgs{occurrence}}, nil)
		require.NoError(t, insertErr)
		_, execErr := pool.Exec(ctx,
			"UPDATE river.river_job SET state = 'completed', finalized_at = NOW() WHERE id = $1", inserted.Job.ID)
		require.NoError(t, execErr)

		done, listErr := occurrenceCompleted(ctx, control.client, KindNightlyAnalysis, occurrence)
		require.NoError(t, listErr)
		assert.True(t, done)
		done, listErr = occurrenceCompleted(ctx, control.client, KindNightlyAnalysis, occurrence.Add(24*time.Hour))
		require.NoError(t, listErr)
		assert.False(t, done)
	})

	t.Run("a build of another release is replaced once per start", func(t *testing.T) {
		builds := func() []*rivertype.JobRow {
			listed, listErr := control.client.JobList(ctx, river.NewJobListParams().Kinds(KindBuildAnalytics))
			require.NoError(t, listErr)
			return listed.Jobs
		}
		engine := &dependencies{logger: slog.New(slog.DiscardHandler), cfg: cfg, startedAt: time.Now().Add(-time.Second)}

		require.NoError(t, engine.replaceOutdatedBuild(ctx, control.client, layoutStub(false)))
		assert.Empty(t, builds(), "the published build is of this release")

		require.NoError(t, engine.replaceOutdatedBuild(ctx, control.client, layoutStub(true)))
		require.Len(t, builds(), 1)
		var args BuildAnalyticsArgs
		require.NoError(t, json.Unmarshal(builds()[0].EncodedArgs, &args))
		assert.False(t, args.Nightly, "a nightly build may be skipped")
		assert.WithinDuration(t, time.Now(), args.Occurrence, time.Minute)

		// The build failed for good: the same engine does not try again.
		_, execErr := pool.Exec(ctx,
			"UPDATE river.river_job SET state = 'discarded', finalized_at = NOW() WHERE kind = $1", KindBuildAnalytics)
		require.NoError(t, execErr)
		require.NoError(t, engine.replaceOutdatedBuild(ctx, control.client, layoutStub(true)))
		assert.Len(t, builds(), 1)

		// The next start does.
		restarted := &dependencies{logger: engine.logger, cfg: cfg, startedAt: time.Now().Add(time.Second)}
		require.NoError(t, restarted.replaceOutdatedBuild(ctx, control.client, layoutStub(true)))
		assert.Len(t, builds(), 2)
		_, execErr = pool.Exec(ctx, "DELETE FROM river.river_job WHERE kind = $1", KindBuildAnalytics)
		require.NoError(t, execErr)
	})

	t.Run("a failed archival year waits for an administrator", func(t *testing.T) {
		args := SyncArchivalContractsArgs{FinYear: 2016}
		first, insertErr := control.client.Insert(ctx, args, nil)
		require.NoError(t, insertErr)
		_, execErr := pool.Exec(ctx,
			"UPDATE river.river_job SET state = 'discarded', finalized_at = NOW() WHERE id = $1", first.Job.ID)
		require.NoError(t, execErr)

		again, insertErr := control.client.Insert(ctx, args, nil)
		require.NoError(t, insertErr)
		assert.True(t, again.UniqueSkippedAsDuplicate)
		assert.Equal(t, first.Job.ID, again.Job.ID)
		_, execErr = pool.Exec(ctx, "DELETE FROM river.river_job WHERE kind IN ($1, $2)",
			KindNightlyAnalysis, KindSyncArchivalContracts)
		require.NoError(t, execErr)
	})

	t.Run("a source outage is repeated when the previous run also failed", func(t *testing.T) {
		finish := func(state string) *rivertype.JobRow {
			inserted, insertErr := control.client.Insert(ctx, SyncRNURegistryArgs{}, nil)
			require.NoError(t, insertErr)
			_, execErr := pool.Exec(ctx,
				"UPDATE river.river_job SET state = $2, finalized_at = NOW() WHERE id = $1", inserted.Job.ID, state)
			require.NoError(t, execErr)
			return inserted.Job
		}
		first := finish("discarded")
		repeated, lookupErr := previousRunFailed(ctx, control.client, first)
		require.NoError(t, lookupErr)
		assert.False(t, repeated, "no earlier run")

		second := finish("discarded")
		repeated, lookupErr = previousRunFailed(ctx, control.client, second)
		require.NoError(t, lookupErr)
		assert.True(t, repeated)

		finish("completed")
		fourth := finish("discarded")
		repeated, lookupErr = previousRunFailed(ctx, control.client, fourth)
		require.NoError(t, lookupErr)
		assert.False(t, repeated, "the run before completed")
		_, execErr := pool.Exec(ctx, "DELETE FROM river.river_job WHERE kind = $1", KindSyncRNURegistry)
		require.NoError(t, execErr)
	})

	t.Run("synchronization pauses once its queues are registered", func(t *testing.T) {
		require.ErrorIs(t, control.SetSyncPaused(ctx, true), adminmodel.ErrNotFound)

		workers := river.NewWorkers()
		river.AddWorker(workers, &idleWorker{})
		engine, clientErr := river.NewClient(riverpgxv5.New(pool), &river.Config{
			Schema: RiverSchema,
			Queues: map[string]river.QueueConfig{
				QueueSync:        {MaxWorkers: 1},
				QueueSyncTenders: {MaxWorkers: 1},
			},
			Workers: workers,
		})
		require.NoError(t, clientErr)
		require.NoError(t, engine.Start(ctx))
		defer func() { require.NoError(t, engine.Stop(context.WithoutCancel(ctx))) }()

		require.Eventually(t, func() bool { return control.SetSyncPaused(ctx, true) == nil },
			20*time.Second, 200*time.Millisecond)
		page, listErr := control.ListJobs(ctx, adminmodel.JobsFilter{Limit: 1})
		require.NoError(t, listErr)
		assert.True(t, page.SyncPaused)

		require.NoError(t, control.SetSyncPaused(ctx, false))
		page, listErr = control.ListJobs(ctx, adminmodel.JobsFilter{Limit: 1})
		require.NoError(t, listErr)
		assert.False(t, page.SyncPaused)
	})
}
