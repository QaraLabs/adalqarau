package jobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	adminmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/admin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
)

const (
	defaultJobsPage = 50
	maxJobsPage     = 200
)

// Control inserts and inspects jobs from a process that does not work them:
// the API runs scheduled jobs on demand, lists jobs for administrators, pauses
// contract synchronization, and schedules export work.
type Control struct {
	pool     *pgxpool.Pool
	client   *river.Client[pgx.Tx]
	cfg      *config.Config
	location *time.Location
}

func NewControl(pool *pgxpool.Pool, cfg *config.Config) (*Control, error) {
	location, err := time.LoadLocation(cfg.Cron.Scheduler.Timezone)
	if err != nil {
		return nil, fmt.Errorf("load scheduler timezone: %w", err)
	}
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: RiverSchema})
	if err != nil {
		return nil, fmt.Errorf("create River insert client: %w", err)
	}
	return &Control{pool: pool, client: client, cfg: cfg, location: location}, nil
}

// ScheduledJobs returns every scheduled job with its next occurrence and its
// latest job.
func (c *Control) ScheduledJobs(ctx context.Context) ([]adminmodel.CronJob, error) {
	jobs := scheduledJobs(c.cfg)
	nightly, _ := findScheduledJob(c.cfg, KindNightlyAnalysis)
	now := time.Now()
	result := make([]adminmodel.CronJob, 0, len(jobs))
	for _, job := range jobs {
		entry := adminmodel.CronJob{JobName: job.kind, Enabled: job.config.IsEnabled()}
		// A nightly step runs when the night starts.
		timing := job
		if job.nightlyStep {
			timing = nightly
		}
		if entry.Enabled && timing.config.IsEnabled() && timing.config.GetSchedule() != "" {
			schedule, err := parseSchedule(timing.config.GetSchedule(), c.location)
			if err != nil {
				return nil, fmt.Errorf("schedule of %s: %w", job.kind, err)
			}
			entry.Schedule = timing.config.GetSchedule()
			next := schedule.Next(now)
			// Reference prices are collected only on Sunday nights. A night
			// schedule that never falls on a Sunday never collects them.
			for range 7 {
				if job.kind != KindCollectEnstruPrices || next.In(c.location).Weekday() == time.Sunday {
					entry.NextRunAt = &next
					break
				}
				next = schedule.Next(next)
			}
		}
		latest, err := c.client.JobList(ctx, river.NewJobListParams().
			Kinds(job.kind).
			OrderBy(river.JobListOrderByID, river.SortOrderDesc).
			First(1))
		if err != nil {
			return nil, fmt.Errorf("latest job of %s: %w", job.kind, err)
		}
		if len(latest.Jobs) == 1 {
			last := jobModel(latest.Jobs[0])
			entry.LastRun = &last
		}
		result = append(result, entry)
	}
	return result, nil
}

// RunScheduledJob inserts an enabled scheduled job to run now. When one is
// already waiting or running, it returns that one.
func (c *Control) RunScheduledJob(ctx context.Context, kind string) (adminmodel.Job, error) {
	job, ok := findScheduledJob(c.cfg, kind)
	if !ok || !job.config.IsEnabled() {
		return adminmodel.Job{}, adminmodel.ErrNotFound
	}
	params := job.insert(time.Now().UTC().Truncate(time.Second))
	inserted, err := c.client.Insert(ctx, params.Args, params.InsertOpts)
	if err != nil {
		return adminmodel.Job{}, fmt.Errorf("insert %s: %w", kind, err)
	}
	return jobModel(inserted.Job), nil
}

// ListJobs returns one page of jobs, newest first, and the state of every
// queue.
func (c *Control) ListJobs(ctx context.Context, filter adminmodel.JobsFilter) (adminmodel.JobsPage, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = defaultJobsPage
	}
	params := river.NewJobListParams().
		OrderBy(river.JobListOrderByID, river.SortOrderDesc).
		First(min(limit, maxJobsPage))
	if filter.Kind != "" {
		params = params.Kinds(filter.Kind)
	}
	if filter.State != "" {
		params = params.States(rivertype.JobState(filter.State))
	}
	if filter.Cursor != "" {
		var cursor river.JobListCursor
		if err := cursor.UnmarshalText([]byte(filter.Cursor)); err != nil {
			return adminmodel.JobsPage{}, fmt.Errorf("%w: %w", adminmodel.ErrInvalidCursor, err)
		}
		params = params.After(&cursor)
	}
	listed, err := c.client.JobList(ctx, params)
	if err != nil {
		return adminmodel.JobsPage{}, fmt.Errorf("list jobs: %w", err)
	}
	page := adminmodel.JobsPage{Jobs: make([]adminmodel.Job, len(listed.Jobs))}
	for i, job := range listed.Jobs {
		page.Jobs[i] = jobModel(job)
	}
	if len(listed.Jobs) == min(limit, maxJobsPage) && listed.LastCursor != nil {
		text, marshalErr := listed.LastCursor.MarshalText()
		if marshalErr != nil {
			return adminmodel.JobsPage{}, fmt.Errorf("encode cursor: %w", marshalErr)
		}
		page.NextCursor = string(text)
	}
	if page.Queues, page.SyncPaused, err = c.queues(ctx); err != nil {
		return adminmodel.JobsPage{}, err
	}
	return page, nil
}

func (c *Control) queues(ctx context.Context) ([]adminmodel.JobQueue, bool, error) {
	listed, err := c.client.QueueList(ctx, river.NewQueueListParams().First(100))
	if err != nil {
		return nil, false, fmt.Errorf("list queues: %w", err)
	}
	queues := make([]adminmodel.JobQueue, len(listed.Queues))
	syncPaused := false
	for i, queue := range listed.Queues {
		queues[i] = adminmodel.JobQueue{Name: queue.Name, Paused: queue.PausedAt != nil}
		if queue.Name == QueueSync && queue.PausedAt != nil {
			syncPaused = true
		}
	}
	return queues, syncPaused, nil
}

// RetryJob makes a job available to run as soon as possible.
func (c *Control) RetryJob(ctx context.Context, id int64) (adminmodel.Job, error) {
	job, err := c.client.JobRetry(ctx, id)
	if errors.Is(err, river.ErrNotFound) {
		return adminmodel.Job{}, adminmodel.ErrNotFound
	}
	if err != nil {
		return adminmodel.Job{}, fmt.Errorf("retry job %d: %w", id, err)
	}
	return jobModel(job), nil
}

// SetSyncPaused pauses or resumes the queues of contract synchronization
// together. A running job finishes its attempt; waiting jobs do not start.
func (c *Control) SetSyncPaused(ctx context.Context, paused bool) error {
	return pgx.BeginFunc(ctx, c.pool, func(tx pgx.Tx) error {
		return c.setSyncPausedTx(ctx, tx, paused)
	})
}

func (c *Control) setSyncPausedTx(ctx context.Context, tx pgx.Tx, paused bool) error {
	for _, queue := range SyncQueues {
		var err error
		if paused {
			err = c.client.QueuePauseTx(ctx, tx, queue, nil)
		} else {
			err = c.client.QueueResumeTx(ctx, tx, queue, nil)
		}
		if errors.Is(err, river.ErrNotFound) {
			// River registers a queue when a job engine starts working it.
			return fmt.Errorf("queue %s is not registered yet: %w", queue, adminmodel.ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("set queue %s paused=%t: %w", queue, paused, err)
		}
	}
	return nil
}

// EnqueueUnloadTx schedules generating an unload request and telling the
// export channel about it, in the transaction that records the request.
func (c *Control) EnqueueUnloadTx(ctx context.Context, tx pgx.Tx, unloadID int64) error {
	if _, err := c.client.InsertManyTx(ctx, tx, []river.InsertManyParams{
		{Args: ExportUnloadArgs{UnloadID: unloadID}},
		{Args: NotifyUnloadCreatedArgs{UnloadID: unloadID}},
	}); err != nil {
		return fmt.Errorf("enqueue unload %d: %w", unloadID, err)
	}
	return nil
}

// EnqueueFailureNotificationTx schedules telling the author that their
// request failed, in the transaction that records the failure.
func (c *Control) EnqueueFailureNotificationTx(ctx context.Context, tx pgx.Tx, unloadID int64) error {
	if _, err := c.client.InsertTx(ctx, tx, NotifyUnloadFailedArgs{UnloadID: unloadID}, nil); err != nil {
		return fmt.Errorf("enqueue failure notification of unload %d: %w", unloadID, err)
	}
	return nil
}

func jobModel(row *rivertype.JobRow) adminmodel.Job {
	job := adminmodel.Job{
		ID:          row.ID,
		Kind:        row.Kind,
		Queue:       row.Queue,
		State:       string(row.State),
		Attempt:     row.Attempt,
		MaxAttempts: row.MaxAttempts,
		Args:        string(row.EncodedArgs),
		CreatedAt:   row.CreatedAt,
		ScheduledAt: row.ScheduledAt,
		AttemptedAt: row.AttemptedAt,
		FinalizedAt: row.FinalizedAt,
	}
	if len(row.Errors) > 0 {
		job.LastError = row.Errors[len(row.Errors)-1].Error
	}
	return job
}
