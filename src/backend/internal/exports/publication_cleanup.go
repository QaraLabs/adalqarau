package exports

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"path"
	"strings"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

var errCommittedPublicationMissing = errors.New("committed unload publication object is missing")

func (s *Service) uploadAndCompleteUnload(
	ctx context.Context,
	unload export.Unload,
	reader *io.PipeReader,
	fileName string,
) error {
	if reader == nil {
		return errors.New("excel stream reader is nil")
	}

	uploadDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = reader.CloseWithError(ctx.Err())
		case <-uploadDone:
		}
	}()
	defer func() {
		close(uploadDone)
		if err := ctx.Err(); err != nil {
			_ = reader.CloseWithError(err)
			return
		}
		_ = reader.Close()
	}()

	bucket := s.s3.GetBucket()
	leaseHash := sha256.Sum256([]byte(unload.LeaseToken))
	publicationToken := hex.EncodeToString(leaseHash[:])
	finalKey := unloadAttemptKey(unload.LeaseToken, fileName)
	stagingKey := path.Join(".staging", fmt.Sprintf("%s-%x", fileName, leaseHash[:16]))

	if err := s.repo.RecordUnloadStagingObject(ctx, unload.ID, bucket, stagingKey, s.workerID, unload.LeaseToken); err != nil {
		return fmt.Errorf("persist unload staging object: %w", err)
	}
	defer s.deleteStagingObject(ctx, unload, bucket, stagingKey)
	workbook := &trackedWorkbook{reader: reader}
	_, err := s.s3.UploadObject(
		ctx,
		bucket,
		stagingKey,
		workbook,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	if workbook.err != nil {
		return fmt.Errorf("generate workbook: %w", workbook.err)
	}
	if err != nil {
		return fmt.Errorf("upload staging file to S3: %w", err)
	}

	if err = s.repo.RecordUnloadPublicationObject(
		ctx,
		unload.ID,
		bucket,
		finalKey,
		publicationToken,
		s.workerID,
		unload.LeaseToken,
	); err != nil {
		return fmt.Errorf("persist unload publication object: %w", err)
	}

	changed, err := s.repo.PublishUnload(
		ctx,
		unload.ID,
		bucket,
		finalKey,
		s.workerID,
		unload.LeaseToken,
		UnloadLeaseDuration,
		func(publishCtx context.Context) error {
			return s.s3.PublishObject(publishCtx, bucket, stagingKey, finalKey)
		},
	)
	if err != nil {
		return fmt.Errorf("publish and complete unload: %w", err)
	}
	if !changed {
		return errors.New("unload lease was lost before publication")
	}
	s.finalizeCommittedPublication(ctx, unload, finalKey, publicationToken)

	unload.Status = export.UnloadStatusCompleted
	unload.OutputBucket = bucket
	unload.OutputKey = finalKey

	// Send notification to general channel
	if notifyErr := s.telegram.NotifyUnloadCompleted(ctx, unload); notifyErr != nil {
		s.logger.ErrorContext(
			ctx,
			"Failed to send telegram notification for unload completion",
			logging.WithError(notifyErr),
		)
	}

	// Send personal notification to user
	if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
		s.logger.ErrorContext(
			ctx,
			"Failed to send personal telegram notification for unload completion",
			logging.WithError(notifyErr),
		)
	}

	return nil
}

// trackedWorkbook remembers why the workbook stopped, so that a failed read of
// the sources is not reported as a failed upload.
type trackedWorkbook struct {
	reader io.Reader
	err    error
}

func (w *trackedWorkbook) Read(buffer []byte) (int, error) {
	n, err := w.reader.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		w.err = err
	}
	return n, err
}

// unloadAttemptKey is the attempt's own object. It names the attempt by a hash,
// because a download link shows the key and a lease token fences the row.
func unloadAttemptKey(leaseToken, fileName string) string {
	leaseHash := sha256.Sum256([]byte(leaseToken))
	return export.UnloadObjectKey(hex.EncodeToString(leaseHash[:16]), fileName)
}

func (s *Service) deleteStagingObject(ctx context.Context, unload export.Unload, bucket, stagingKey string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := s.s3.DeleteObject(cleanupCtx, bucket, stagingKey); err != nil {
		s.logger.ErrorContext(cleanupCtx, "Failed to delete unload staging object; durable cleanup will retry", logging.WithError(err))
		return
	}
	if err := s.repo.ClearUnloadStagingObject(cleanupCtx, unload.ID, stagingKey, s.workerID, unload.LeaseToken); err != nil {
		s.logger.ErrorContext(cleanupCtx, "Failed to clear unload staging cleanup state", logging.WithError(err))
	}
}

func (s *Service) finalizeCommittedPublication(ctx context.Context, unload export.Unload, key, publicationToken string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := s.repo.ClearUnloadPublicationObject(
		cleanupCtx,
		unload.ID,
		key,
		publicationToken,
		s.workerID,
		unload.LeaseToken,
	); err != nil {
		s.logger.ErrorContext(cleanupCtx, "Failed to clear unload publication state; durable cleanup will retry", logging.WithError(err))
	}
}

func (s *Service) ProcessUnloadPublicationCleanupOnce(ctx context.Context) (int, error) {
	processed := 0
	for processed < UnloadPublicationCleanupBatchSize {
		cleanup, err := s.repo.ClaimNextUnloadPublicationCleanup(
			ctx,
			s.workerID,
			UnloadLeaseDuration,
			UnloadPublicationCleanupLeaseDuration,
		)
		if errors.Is(err, export.ErrNoPendingWork) {
			return processed, nil
		}
		if err != nil {
			return processed, err
		}
		processed++
		if err = s.reconcileUnloadPublication(ctx, cleanup); err != nil {
			retryDelay := unloadPublicationCleanupRetryDelay(cleanup.Attempts)
			failure := export.UnloadPublicationFailure{
				Attempts: cleanup.Attempts, NextRetryAt: time.Now().Add(retryDelay),
			}
			persistedFailure, failErr := s.repo.FailUnloadPublicationCleanup(
				ctx,
				cleanup,
				s.workerID,
				err,
				retryDelay,
			)
			if failErr == nil {
				failure = persistedFailure
			}
			logUnloadPublicationReconciliationFailure(ctx, s.logger, cleanup, failure, err)
			if failErr != nil {
				return processed, fmt.Errorf("persist publication reconciliation failure for unload %d: %w", cleanup.UnloadID, failErr)
			}
			continue
		}
		if err = s.repo.CompleteUnloadPublicationCleanup(ctx, cleanup, s.workerID); err != nil {
			return processed, err
		}
	}
	return processed, nil
}

func (s *Service) reconcileUnloadPublication(ctx context.Context, cleanup export.UnloadPublicationCleanup) error {
	exists, err := s.s3.FileExists(ctx, cleanup.Bucket, cleanup.Key)
	if err != nil {
		return fmt.Errorf("inspect publication object: %w", err)
	}
	if cleanup.Status == export.UnloadStatusCompleted {
		if !exists {
			return errCommittedPublicationMissing
		}
		return nil
	}
	if !exists {
		return nil
	}
	if err = s.s3.DeleteObject(ctx, cleanup.Bucket, cleanup.Key); err != nil {
		return fmt.Errorf("delete uncommitted publication object: %w", err)
	}
	return nil
}

func unloadPublicationCleanupRetryDelay(attempt int32) time.Duration {
	delay := UnloadPublicationCleanupRetryDelay
	for current := int32(1); current < attempt && delay < UnloadPublicationCleanupMaxRetryDelay; current++ {
		if delay > UnloadPublicationCleanupMaxRetryDelay/2 {
			delay = UnloadPublicationCleanupMaxRetryDelay
			break
		}
		delay *= 2
	}
	half := delay / 2
	return half + time.Duration(rand.Int64N(int64(delay-half)+1))
}

func logUnloadPublicationReconciliationFailure(
	ctx context.Context,
	logger *slog.Logger,
	cleanup export.UnloadPublicationCleanup,
	failure export.UnloadPublicationFailure,
	reconciliationErr error,
) {
	objectHash := sha256.Sum256([]byte(cleanup.Bucket + "\x00" + cleanup.Key))
	errorKind := "unknown"
	switch {
	case errors.Is(reconciliationErr, errCommittedPublicationMissing):
		errorKind = "committed_object_missing"
	case strings.Contains(reconciliationErr.Error(), "inspect publication object"):
		errorKind = "object_inspection_failed"
	case strings.Contains(reconciliationErr.Error(), "delete uncommitted publication object"):
		errorKind = "object_deletion_failed"
	}
	logger.ErrorContext(
		ctx,
		"Unload publication reconciliation failed",
		slog.String("event", "unload_publication_reconciliation_failed"),
		slog.String("metric_name", "unload_publication_reconciliation_failures_total"),
		slog.Int("metric_value", 1),
		slog.Int64("unload_id", cleanup.UnloadID),
		slog.String("state", unloadPublicationState(cleanup.Status)),
		slog.String("object_id", hex.EncodeToString(objectHash[:16])),
		slog.Int("attempt_count", int(failure.Attempts)),
		slog.Time("next_retry_at", failure.NextRetryAt.UTC()),
		slog.String("error_kind", errorKind),
	)
}

func unloadPublicationState(status export.Status) string {
	switch status {
	case export.UnloadStatusCreated:
		return "created"
	case export.UnloadStatusInProgress:
		return "in_progress"
	case export.UnloadStatusCompleted:
		return "completed"
	case export.UnloadStatusFailed:
		return "failed"
	case export.UnloadStatusCanceled:
		return "canceled"
	default:
		return "unknown"
	}
}

func (s *Service) ProcessUnloadStagingCleanupOnce(ctx context.Context) (int, error) {
	processed := 0
	for processed < UnloadStagingCleanupBatchSize {
		cleanup, err := s.repo.ClaimNextUnloadStagingCleanup(
			ctx,
			s.workerID,
			UnloadLeaseDuration,
			UnloadStagingCleanupLeaseDuration,
		)
		if errors.Is(err, export.ErrNoPendingWork) {
			return processed, nil
		}
		if err != nil {
			return processed, err
		}
		processed++
		if err = s.s3.DeleteObject(ctx, cleanup.Bucket, cleanup.Key); err != nil {
			if failErr := s.repo.FailUnloadStagingCleanup(ctx, cleanup, s.workerID, err, UnloadStagingCleanupRetryDelay); failErr != nil {
				return processed, errors.Join(err, failErr)
			}
			continue
		}
		if err = s.repo.CompleteUnloadStagingCleanup(ctx, cleanup, s.workerID); err != nil {
			return processed, err
		}
	}
	return processed, nil
}
