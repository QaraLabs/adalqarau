package unloadexcel

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

var errUnloadLeaseLost = errors.New("unload lease was lost")

func (s *Service) ProcessUnloadRequests(ctx context.Context) error {
	const op = "unload_excel.Service.ProcessUnloadRequests"

	processed, err := s.ProcessUnloadRequestsOnce(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if processed > 0 {
		s.logger.InfoContext(
			ctx,
			"Completed unload request processing cycle",
			slog.String("operation", op),
			slog.Int("processed", processed),
		)
	}

	return nil
}

func (s *Service) ProcessUnloadRequestsOnce(ctx context.Context) (int, error) {
	const op = "unload_excel.Service.ProcessUnloadRequestsOnce"

	processed, publicationCleanupErr := s.ProcessUnloadPublicationCleanupOnce(ctx)
	if publicationCleanupErr != nil {
		s.logger.ErrorContext(ctx, "Unload publication reconciliation failed", logging.WithError(publicationCleanupErr))
	}
	stagingProcessed, stagingCleanupErr := s.ProcessUnloadStagingCleanupOnce(ctx)
	processed += stagingProcessed
	if stagingCleanupErr != nil {
		s.logger.ErrorContext(ctx, "Stale unload staging cleanup failed", logging.WithError(stagingCleanupErr))
	}
	for {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return processed, fmt.Errorf("%s: %w", op, ctx.Err())
		default:
		}

		unload, err := s.repo.ClaimNextUnloadRequest(
			ctx,
			s.workerID,
			UnloadLeaseDuration,
			UnloadMaxAttempts,
			UnloadDeadLetterBatchSize,
			UnloadLeaseExpiredDiagnostic,
		)
		if err != nil {
			if errors.Is(err, export.ErrNoPendingWork) {
				s.logger.InfoContext(ctx, "No more unload requests to process", slog.String("operation", op))
				break
			}
			return processed, fmt.Errorf("%s: claim next unload request: %w", op, err)
		}

		if err = s.ProcessSingleUnloadRequest(ctx, unload); err != nil {
			s.logger.ErrorContext(
				ctx,
				"Process unload request",
				slog.String("operation", op),
				logging.WithError(err),
				"unload_id",
				unload.ID,
			)
			processed++
			continue
		}

		s.logger.InfoContext(
			ctx,
			"Successfully processed unload request",
			slog.String("operation", op),
			slog.Int64("unload_id", unload.ID),
		)
		processed++
	}

	notificationCount, notificationErr := s.ProcessUnloadCreationNotificationsOnce(ctx)
	processed += notificationCount
	if notificationErr != nil {
		s.logger.ErrorContext(
			ctx,
			"Unload creation notification processing failed",
			slog.String("operation", op),
			logging.WithError(notificationErr),
		)
	}
	if err := ctx.Err(); err != nil {
		return processed, fmt.Errorf("%s: %w", op, err)
	}
	if cleanupErr := errors.Join(publicationCleanupErr, stagingCleanupErr); cleanupErr != nil {
		return processed, fmt.Errorf("%s: reconcile unload objects: %w", op, cleanupErr)
	}

	return processed, nil
}

func (s *Service) ProcessSingleUnloadRequest(ctx context.Context, unload export.Unload) error {
	const op = "unload_excel.Service.ProcessSingleUnloadRequest"

	if unload.LeaseToken == "" {
		return fmt.Errorf("%s: lease token is required", op)
	}

	err := s.processWithLease(ctx, unload, func(processCtx context.Context) error {
		if s.allIndicatorsSpool == nil {
			return errors.New("export spool budget is not configured")
		}
		spoolCtx, releaseSpool, spoolErr := s.allIndicatorsSpool.Begin(processCtx)
		if spoolErr != nil {
			return fmt.Errorf("admit export spool: %w", spoolErr)
		}
		defer func() {
			if releaseErr := releaseSpool(); releaseErr != nil {
				s.logger.ErrorContext(spoolCtx, "Failed to release export spool", logging.WithError(releaseErr))
			}
		}()

		reader, fileName, generateErr := s.generateExcelFile(spoolCtx, unload)
		if generateErr != nil {
			if reader != nil {
				_ = reader.Close()
			}
			return fmt.Errorf("generate Excel file for unload %d: %w", unload.ID, generateErr)
		}
		return s.uploadAndCompleteUnload(spoolCtx, unload, reader, fileName)
	})
	if err != nil {
		s.markUnloadFailed(ctx, unload, err)
		return fmt.Errorf("%s: process unload %d: %w", op, unload.ID, err)
	}

	s.logger.InfoContext(
		ctx,
		"Successfully processed unload request",
		slog.String("operation", op),
		slog.Int64("unload_id", unload.ID),
	)
	return nil
}

func (s *Service) ProcessSingleUnloadRequestByID(ctx context.Context, unloadID int64) error {
	const op = "unload_excel.Service.ProcessSingleUnloadRequestByID"

	unload, err := s.repo.ClaimUnloadRequestByID(
		ctx,
		unloadID,
		s.workerID,
		UnloadLeaseDuration,
		UnloadMaxAttempts,
		UnloadLeaseExpiredDiagnostic,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err = s.ProcessSingleUnloadRequest(ctx, unload); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) markUnloadFailed(ctx context.Context, unload export.Unload, unloadErr error) {
	status, changed, err := s.repo.FailUnload(
		ctx,
		unload.ID,
		unloadErr,
		s.workerID,
		unload.LeaseToken,
		UnloadMaxAttempts,
		UnloadRetryDelay,
	)
	if err != nil {
		s.logger.ErrorContext(ctx, "Failed to persist unload failure", logging.WithError(err))
		return
	}
	if !changed || status != export.UnloadStatusFailed {
		return
	}

	unload.Status = export.UnloadStatusFailed
	if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
		s.logger.ErrorContext(
			ctx,
			"Failed to send personal telegram notification for unload failure",
			logging.WithError(notifyErr),
		)
	}
}

type unloadLeaseGuardKey struct{}

func (s *Service) processWithLease(
	ctx context.Context,
	unload export.Unload,
	work func(context.Context) error,
) error {
	return s.processWithLeaseInterval(ctx, unload, UnloadLeaseRenewInterval, work)
}

func (s *Service) processWithLeaseInterval(
	ctx context.Context,
	unload export.Unload,
	interval time.Duration,
	work func(context.Context) error,
) error {
	processCtx, cancelProcess := context.WithCancel(ctx)
	defer cancelProcess()
	leaseGuard := &sync.RWMutex{}
	processCtx = context.WithValue(processCtx, unloadLeaseGuardKey{}, leaseGuard)

	renewalCtx, cancelRenewal := context.WithCancel(ctx)
	defer cancelRenewal()

	stop := make(chan struct{})
	done := make(chan struct{})
	lost := make(chan error, 1)
	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				select {
				case <-renewalCtx.Done():
					return
				default:
				}

				renewCtx, cancelRenew := context.WithTimeout(
					renewalCtx,
					UnloadLeaseRenewTimeout,
				)
				leaseGuard.RLock()
				if renewalCtx.Err() != nil {
					leaseGuard.RUnlock()
					cancelRenew()
					return
				}
				ok, err := s.repo.RenewUnloadLease(
					renewCtx,
					unload.ID,
					s.workerID,
					unload.LeaseToken,
					UnloadLeaseDuration,
				)
				leaseGuard.RUnlock()
				cancelRenew()
				if err != nil {
					if renewalCtx.Err() != nil {
						return
					}
					lost <- fmt.Errorf("renew unload lease: %w", err)
					cancelProcess()
					return
				}
				if !ok {
					lost <- errUnloadLeaseLost
					cancelProcess()
					return
				}
			case <-stop:
				return
			case <-renewalCtx.Done():
				return
			}
		}
	}()

	workErr := work(processCtx)
	cancelRenewal()
	close(stop)
	<-done

	if workErr == nil {
		return nil
	}
	if errors.Is(workErr, context.Canceled) {
		select {
		case leaseErr := <-lost:
			return leaseErr
		default:
		}
	}
	return workErr
}

// generateFileName creates a filename with format: {indicator_name}_{id}_{hash}.xlsx
// where hash is derived from the unload ID using the same password hashing algorithm.
func generateFileName(indicatorName string, id int64, secretKey string) (string, error) {
	// Validate secret key
	if secretKey == "" {
		return "", errors.New("secret key cannot be empty")
	}

	// Convert ID to string to use as input for hash generation
	idStr := strconv.FormatInt(id, 10)

	// Generate hash using HMAC-SHA256
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(idStr))
	fullHash := hex.EncodeToString(h.Sum(nil))

	const hashLength = 10
	// Take first 10 characters of the hash
	shortHash := fullHash
	if len(fullHash) > hashLength {
		shortHash = fullHash[:hashLength]
	}

	return fmt.Sprintf("%s_%d_%s.xlsx", indicatorName, id, shortHash), nil
}
