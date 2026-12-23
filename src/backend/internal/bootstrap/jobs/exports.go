package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/unloadexcel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
)

// notificationTimeout bounds one attempt at a Telegram notification.
const notificationTimeout = time.Minute

// outdatedBuildWait is how often an export that needs the next analytics
// build tries again.
const outdatedBuildWait = 10 * time.Minute

// exportWorkers generate exports and send their notifications. Each job
// carries only the unload's identifier; unload_requests is the record users
// see.
type exportWorkers struct {
	service *exports.Service
}

func newExportWorkers(
	ctx context.Context,
	logger *slog.Logger,
	cfg *config.Config,
	pool *pgxpool.Pool,
	queries *db.Queries,
) (*exportWorkers, error) {
	queue, err := NewControl(pool, cfg)
	if err != nil {
		return nil, err
	}
	service, err := unloadexcel.BuildWorker(ctx, cfg, unloadexcel.Dependencies{
		Logger:   logger,
		TxSource: pool,
		Queries:  queries,
		Queue:    queue,
	})
	if err != nil {
		return nil, fmt.Errorf("create unload excel service: %w", err)
	}
	return &exportWorkers{service: service}, nil
}

func (e *exportWorkers) register(workers *river.Workers) {
	river.AddWorker(workers, &exportUnloadWorker{service: e.service})
	river.AddWorker(workers, &notifyUnloadCreatedWorker{service: e.service})
	river.AddWorker(workers, &notifyUnloadFailedWorker{service: e.service})
}

// reconcileObjects removes staging and publication objects that a failed or
// interrupted export left behind.
func (e *exportWorkers) reconcileObjects(ctx context.Context) error {
	return e.service.ReconcileObjects(ctx)
}

type exportUnloadWorker struct {
	river.WorkerDefaults[ExportUnloadArgs]

	service *exports.Service
}

func (w *exportUnloadWorker) Timeout(*river.Job[ExportUnloadArgs]) time.Duration {
	return exports.UnloadAttemptTimeout
}

// Work runs one attempt. The last attempt marks the request failed and tells
// its author. A request that waits for the next analytics build is tried
// again later without spending an attempt.
func (w *exportUnloadWorker) Work(ctx context.Context, job *river.Job[ExportUnloadArgs]) error {
	err := w.service.ProcessUnload(ctx, job.Args.UnloadID, job.Attempt >= job.MaxAttempts)
	if errors.Is(err, exports.ErrUnloadWaitsForBuild) {
		return river.JobSnooze(outdatedBuildWait)
	}
	return err
}

type notifyUnloadCreatedWorker struct {
	river.WorkerDefaults[NotifyUnloadCreatedArgs]

	service *exports.Service
}

func (w *notifyUnloadCreatedWorker) Timeout(*river.Job[NotifyUnloadCreatedArgs]) time.Duration {
	return notificationTimeout
}

func (w *notifyUnloadCreatedWorker) Work(ctx context.Context, job *river.Job[NotifyUnloadCreatedArgs]) error {
	return w.service.NotifyUnloadCreated(ctx, job.Args.UnloadID)
}

type notifyUnloadFailedWorker struct {
	river.WorkerDefaults[NotifyUnloadFailedArgs]

	service *exports.Service
}

func (w *notifyUnloadFailedWorker) Timeout(*river.Job[NotifyUnloadFailedArgs]) time.Duration {
	return notificationTimeout
}

func (w *notifyUnloadFailedWorker) Work(ctx context.Context, job *river.Job[NotifyUnloadFailedArgs]) error {
	return w.service.NotifyUnloadFailed(ctx, job.Args.UnloadID)
}
