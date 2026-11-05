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
	a.jobFailed(ctx, kind, err)
	return river.JobCancel(err)
}

// HandleError reports a job's final failure. River calls it for every failed
// attempt except explicit cancellations, which settle reports itself. Tender
// participant jobs are many and individually unimportant; the admin view
// lists the ones that failed.
func (a *alerter) HandleError(ctx context.Context, job *rivertype.JobRow, err error) *river.ErrorHandlerResult {
	if job.Attempt >= job.MaxAttempts && job.Kind != KindSyncTenderParticipants {
		a.jobFailed(ctx, job.Kind, err)
	}
	return nil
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
