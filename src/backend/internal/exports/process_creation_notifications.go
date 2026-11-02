package exports

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

// unloadNotifications is a notification a row owes, delivered under its own
// lease so that it outlives whichever worker held the export.
type unloadNotifications struct {
	claim      func(context.Context, string, time.Duration) (export.UnloadCreationNotification, error)
	send       func(context.Context, export.Unload) error
	complete   func(context.Context, int64, string, string) (bool, error)
	fail       func(context.Context, int64, error, string, string, time.Duration) (bool, error)
	retryDelay time.Duration
}

func (s *Service) creationNotifications() unloadNotifications {
	return unloadNotifications{
		claim:      s.repo.ClaimNextUnloadCreationNotification,
		send:       s.telegram.NotifyUnloadCreated,
		complete:   s.repo.CompleteUnloadCreationNotification,
		fail:       s.repo.FailUnloadCreationNotification,
		retryDelay: UnloadCreationNotificationRetryDelay,
	}
}

// failureNotifications tells the owners of dead-lettered rows: a worker that
// fails an export tells its owner itself, but a crashed one cannot.
func (s *Service) failureNotifications() unloadNotifications {
	return unloadNotifications{
		claim: func(ctx context.Context, workerID string, lease time.Duration) (export.UnloadCreationNotification, error) {
			return s.repo.ClaimNextUnloadFailureNotification(ctx, workerID, lease, UnloadFailureNotificationMaxAttempts)
		},
		send:       s.telegram.NotifyUserUnloadCompleted,
		complete:   s.repo.CompleteUnloadFailureNotification,
		fail:       s.repo.FailUnloadFailureNotification,
		retryDelay: UnloadFailureNotificationRetryDelay,
	}
}

func (s *Service) ProcessUnloadCreationNotificationsOnce(ctx context.Context) (int, error) {
	return s.processUnloadCreationNotifications(
		ctx,
		UnloadCreationNotificationBatchSize,
		UnloadCreationNotificationBatchTimeout,
	)
}

// ProcessUnloadFailureNotificationsOnce delivers the notices dead-lettered rows
// owe. A send that succeeds but is not recorded, because the worker died
// between the two, is sent again when its lease expires.
func (s *Service) ProcessUnloadFailureNotificationsOnce(ctx context.Context) (int, error) {
	return s.processUnloadNotifications(
		ctx,
		s.failureNotifications(),
		UnloadCreationNotificationBatchSize,
		UnloadCreationNotificationBatchTimeout,
	)
}

func (s *Service) processUnloadCreationNotifications(
	ctx context.Context,
	limit int,
	timeout time.Duration,
) (int, error) {
	return s.processUnloadNotifications(ctx, s.creationNotifications(), limit, timeout)
}

func (s *Service) processUnloadNotifications(
	ctx context.Context,
	queue unloadNotifications,
	limit int,
	timeout time.Duration,
) (int, error) {
	batchCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	processed := 0
	for processed < limit {
		if err := ctx.Err(); err != nil {
			return processed, fmt.Errorf("process unload notifications: %w", err)
		}
		if errors.Is(batchCtx.Err(), context.DeadlineExceeded) {
			return processed, nil
		}

		notification, err := queue.claim(batchCtx, s.workerID, UnloadCreationNotificationLeaseDuration)
		if errors.Is(err, export.ErrNoPendingWork) {
			return processed, nil
		}
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return processed, nil
		}
		if err != nil {
			return processed, fmt.Errorf("claim notification: %w", err)
		}

		processed++
		if err = s.processUnloadNotification(batchCtx, queue, notification); err != nil {
			s.logger.ErrorContext(
				ctx,
				"Process unload notification",
				slog.Int64("unload_id", notification.Unload.ID),
				logging.WithError(err),
			)
		}
	}

	return processed, nil
}

func (s *Service) processUnloadCreationNotification(
	ctx context.Context,
	notification export.UnloadCreationNotification,
) error {
	return s.processUnloadNotification(ctx, s.creationNotifications(), notification)
}

func (s *Service) processUnloadNotification(
	ctx context.Context,
	queue unloadNotifications,
	notification export.UnloadCreationNotification,
) (err error) {
	unload := notification.Unload
	err = queue.send(ctx, unload)
	if err != nil {
		failed, failErr := queue.fail(
			ctx,
			unload.ID,
			err,
			s.workerID,
			notification.LeaseToken,
			queue.retryDelay,
		)
		if failErr != nil {
			return fmt.Errorf("persist notification failure: %w", failErr)
		}
		if !failed {
			return errUnloadLeaseLost
		}
		return fmt.Errorf("send notification: %w", err)
	}

	completed, err := queue.complete(ctx, unload.ID, s.workerID, notification.LeaseToken)
	if err != nil {
		return fmt.Errorf("complete notification: %w", err)
	}
	if !completed {
		return errUnloadLeaseLost
	}

	return nil
}
