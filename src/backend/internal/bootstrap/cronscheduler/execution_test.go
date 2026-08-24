package cronscheduler

import (
	"context"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	cronjobs "github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/cronjobs/registry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/repository/scheduledrun"
)

type executionRepository struct {
	run             scheduledrun.Run
	deferred        bool
	failedPermanent bool
}

func (r *executionRepository) Claim(
	context.Context,
	string,
	time.Duration,
) (scheduledrun.Run, bool, error) {
	return r.run, true, nil
}
func (*executionRepository) Complete(context.Context, scheduledrun.Run) error { return nil }
func (*executionRepository) ExtendLease(context.Context, scheduledrun.Run, time.Duration) error {
	return nil
}
func (r *executionRepository) FailPermanent(
	context.Context,
	scheduledrun.Run,
	error,
) error {
	r.failedPermanent = true
	return nil
}
func (*executionRepository) Fail(context.Context, scheduledrun.Run, error, time.Duration) error {
	return nil
}
func (r *executionRepository) Defer(context.Context, scheduledrun.Run, time.Duration) error {
	r.deferred = true
	return nil
}

type executionLock struct{ acquired bool }

func (l executionLock) TryAcquireJobLock(
	context.Context,
	string,
) (advisoryJobLock, bool, error) {
	return noopJobLock{}, l.acquired, nil
}

type noopJobLock struct{}

func (noopJobLock) Release(context.Context) error { return nil }

func TestRunScheduledRunOnceDefersWithoutJobLock(t *testing.T) {
	repository := &executionRepository{run: scheduledrun.Run{ID: 1, JobName: "job"}}
	processed, err := runScheduledRunOnce(
		context.Background(), &config.Config{}, repository,
		cronjobs.Dependencies{}, executionLock{}, "scheduler",
	)
	if err != nil || processed != 0 || !repository.deferred {
		t.Fatalf("processed=%d deferred=%v err=%v", processed, repository.deferred, err)
	}
}

func TestRunScheduledRunOncePermanentlyFailsUnknownJob(t *testing.T) {
	repository := &executionRepository{run: scheduledrun.Run{ID: 1, JobName: "unknown"}}
	processed, err := runScheduledRunOnce(
		context.Background(), &config.Config{}, repository,
		cronjobs.Dependencies{}, executionLock{acquired: true}, "scheduler",
	)
	if err != nil || processed != 1 || !repository.failedPermanent {
		t.Fatalf(
			"processed=%d permanently_failed=%v err=%v",
			processed,
			repository.failedPermanent,
			err,
		)
	}
}
