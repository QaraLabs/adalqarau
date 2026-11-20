package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	postgreskv "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/postgres_kv"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/syncing"
	"github.com/QaraLabs/adalqarau/src/backend/internal/telegram"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// alertRepeatInterval is how long an unresolved condition stays quiet after
// it was reported.
const alertRepeatInterval = 6 * time.Hour

// Notifier delivers operational alerts to the people running the system.
type Notifier interface {
	Notify(ctx context.Context, text string) error
}

type telegramNotifier struct {
	adapter *telegram.HTTPAdapter
	topicID *int
}

func (n telegramNotifier) Notify(ctx context.Context, text string) error {
	return n.adapter.SendMessage(ctx, text, n.topicID)
}

// alerter reports operational conditions once per repeat interval.
type alerter struct {
	logger   *slog.Logger
	notifier Notifier
	sent     *postgreskv.Client
}

func (a *alerter) raise(ctx context.Context, key, text string) error {
	storeKey := "ops_alert:" + key
	sent, err := a.sent.Get(ctx, storeKey)
	if err != nil {
		return fmt.Errorf("read alert state: %w", err)
	}
	if sent != "" {
		return nil
	}
	a.logger.WarnContext(ctx, "Operational alert", slog.String("alert", key), slog.String("text", text))
	if err = a.notifier.Notify(ctx, text); err != nil {
		return fmt.Errorf("send alert %s: %w", key, err)
	}
	if err = a.sent.Set(ctx, storeKey, time.Now().UTC().Format(time.RFC3339), alertRepeatInterval); err != nil {
		return fmt.Errorf("store alert state: %w", err)
	}
	return nil
}

func (a *alerter) jobFailed(ctx context.Context, kind string, jobErr any) {
	text := fmt.Sprintf("Job %s failed after its final attempt: %v", kind, jobErr)
	if err := a.raise(ctx, "job_failed:"+kind, text); err != nil {
		a.logger.ErrorContext(ctx, "Operational alert failed", slog.String("job", kind), logging.WithError(err))
	}
}

// settle turns a handler error into the outcome River records. A source that
// rejected the request itself cannot be helped by repeating it, so the job is
// cancelled and reported at once instead of spending its attempts.
func (a *alerter) settle(ctx context.Context, kind string, err error) error {
	if err == nil || syncing.IsProcurementRetryable(err) {
		return err
	}
	if syncing.IsProcurementAuthenticationError(err) {
		a.credentialsRejected(ctx, kind, err)
	} else {
		a.jobFailed(ctx, kind, err)
	}
	return river.JobCancel(err)
}

// credentialsRejected reports a rejected Goszakup token. Every job that talks
// to the source fails the same way until someone renews the token or the
// source allows this server again, so the jobs share one alert that names the
// action instead of each reporting its own failure.
func (a *alerter) credentialsRejected(ctx context.Context, kind string, err error) {
	text := fmt.Sprintf("Goszakup rejects the API credentials: every synchronization job fails until "+
		"the token is renewed or this server is allowed again. First failed job: %s: %v", kind, err)
	if raiseErr := a.raise(ctx, "goszakup_credentials", text); raiseErr != nil {
		a.logger.ErrorContext(ctx, "Operational alert failed", slog.String("job", kind), logging.WithError(raiseErr))
	}
}

// HandleError reports a job's final failure. River calls it for every failed
// attempt except explicit cancellations, which settle reports itself. Tender
// participant jobs are many and individually unimportant; the admin view
// lists the ones that failed.
//
// Goszakup goes down for an hour or two now and then, and the next occurrence
// picks up what a failed one missed. A job that lost one occurrence to such an
// outage is therefore only logged; it is reported once the previous
// occurrence of the same job was lost too.
func (a *alerter) HandleError(ctx context.Context, job *rivertype.JobRow, err error) *river.ErrorHandlerResult {
	if job.Attempt < job.MaxAttempts || job.Kind == KindSyncTenderParticipants {
		return nil
	}
	if !syncing.IsProcurementUnavailable(err) {
		a.jobFailed(ctx, job.Kind, err)
		return nil
	}
	var repeated bool
	client, lookupErr := river.ClientFromContextSafely[pgx.Tx](ctx)
	if lookupErr == nil {
		repeated, lookupErr = previousRunFailed(ctx, client, job)
	}
	if lookupErr != nil {
		a.logger.ErrorContext(ctx, "Look up previous run", slog.String("job", job.Kind), logging.WithError(lookupErr))
	}
	if repeated || lookupErr != nil {
		a.jobFailed(ctx, job.Kind, fmt.Errorf("second run in a row with Goszakup unavailable: %w", err))
		return nil
	}
	a.logger.WarnContext(ctx, "Job gave up on an unavailable Goszakup; the next run retries",
		slog.String("job", job.Kind), slog.Int64("job_id", job.ID), logging.WithError(err))
	return nil
}

// previousRunFailed reports whether the run of the same kind that finished
// before job did not complete.
func previousRunFailed(ctx context.Context, client *river.Client[pgx.Tx], job *rivertype.JobRow) (bool, error) {
	previous, err := client.JobList(ctx, river.NewJobListParams().
		Kinds(job.Kind).
		States(rivertype.JobStateCompleted, rivertype.JobStateDiscarded, rivertype.JobStateCancelled).
		Where("id < @id", river.NamedArgs{"id": job.ID}).
		OrderBy(river.JobListOrderByID, river.SortOrderDesc).
		First(1))
	if err != nil {
		return false, fmt.Errorf("list previous %s runs: %w", job.Kind, err)
	}
	return len(previous.Jobs) == 1 && previous.Jobs[0].State != rivertype.JobStateCompleted, nil
}

func (a *alerter) HandlePanic(
	ctx context.Context,
	job *rivertype.JobRow,
	panicVal any,
	trace string,
) *river.ErrorHandlerResult {
	a.logger.ErrorContext(ctx, "Job panicked",
		slog.String("job", job.Kind), slog.Int64("job_id", job.ID),
		slog.Any("panic", panicVal), slog.String("trace", trace))
	if job.Attempt >= job.MaxAttempts {
		a.jobFailed(ctx, job.Kind, panicVal)
	}
	return nil
}
