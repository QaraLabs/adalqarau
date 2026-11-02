package unloadexcel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
)

func (s *Service) ProcessUnloadCreationNotificationsOnce(ctx context.Context) (int, error) {
	return s.processUnloadCreationNotifications(
		ctx,
		UnloadCreationNotificationBatchSize,
		UnloadCreationNotificationBatchTimeout,
	)
}

func (s *Service) processUnloadCreationNotifications(
	ctx context.Context,
	limit int,
	timeout time.Duration,
) (int, error) {
	const op = "unload_excel.Service.ProcessUnloadCreationNotificationsOnce"

	batchCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	processed := 0
	for processed < limit {
		if err := ctx.Err(); err != nil {
			return processed, fmt.Errorf("%s: %w", op, err)
		}
		if errors.Is(batchCtx.Err(), context.DeadlineExceeded) {
			return processed, nil
		}

		notification, err := s.repo.ClaimNextUnloadCreationNotification(
			batchCtx,
			s.workerID,
			UnloadCreationNotificationLeaseDuration,
		)
		if errors.Is(err, export.ErrNoPendingWork) {
			return processed, nil
		}
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return processed, nil
		}
		if err != nil {
			return processed, fmt.Errorf("%s: claim notification: %w", op, err)
		}

		processed++
		if err = s.processUnloadCreationNotification(batchCtx, notification); err != nil {
			s.logger.ErrorContext(
				ctx,
				"Process unload creation notification",
				slog.String("operation", op),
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
) (err error) {
	unload := notification.Unload
	err = s.telegram.NotifyUnloadCreated(ctx, unload)
	if err != nil {
		failed, failErr := s.repo.FailUnloadCreationNotification(
			ctx,
			unload.ID,
			err,
			s.workerID,
			notification.LeaseToken,
			UnloadCreationNotificationRetryDelay,
		)
		if failErr != nil {
			return fmt.Errorf("persist notification failure: %w", failErr)
		}
		if !failed {
			return errUnloadLeaseLost
		}
		return fmt.Errorf("send notification: %w", err)
	}

	completed, err := s.repo.CompleteUnloadCreationNotification(
		ctx,
		unload.ID,
		s.workerID,
		notification.LeaseToken,
	)
	if err != nil {
		return fmt.Errorf("complete notification: %w", err)
	}
	if !completed {
		return errUnloadLeaseLost
	}

	return nil
}
