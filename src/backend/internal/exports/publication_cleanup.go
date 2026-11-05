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

// errCleanupBookkeeping marks an object whose outcome could not be recorded.
// Reconciliation stops on it, because the record would come up again at once.
var errCleanupBookkeeping = errors.New("record unload object cleanup")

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

	if err := s.repo.RecordUnloadStagingObject(ctx, unload.ID, bucket, stagingKey, unload.LeaseToken); err != nil {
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
		unload.LeaseToken,
	); err != nil {
		return fmt.Errorf("persist unload publication object: %w", err)
	}

	changed, err := s.repo.PublishUnload(
		ctx,
		unload.ID,
		bucket,
		finalKey,
		unload.LeaseToken,
		func(publishCtx context.Context) error {
			return s.s3.PublishObject(publishCtx, bucket, stagingKey, finalKey)
		},
	)
	if err != nil {
		return fmt.Errorf("publish and complete unload: %w", err)
	}
	if !changed {
		return fmt.Errorf("publish unload: %w", errUnloadLeaseLost)
	}
	s.finalizeCommittedPublication(ctx, export.UnloadPublicationCleanup{
		UnloadID: unload.ID, Status: export.UnloadStatusCompleted, Bucket: bucket, Key: finalKey,
		PublicationToken: publicationToken,
	})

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
// because a download link shows the key and the lease token fences the row.
func unloadAttemptKey(leaseToken, fileName string) string {
	leaseHash := sha256.Sum256([]byte(leaseToken))
	return export.UnloadObjectKey(hex.EncodeToString(leaseHash[:16]), fileName)
}

// deleteStagingObject removes the attempt's staging object however the attempt
// ended. What it cannot remove stays recorded for reconciliation.
func (s *Service) deleteStagingObject(ctx context.Context, unload export.Unload, bucket, stagingKey string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), unloadSettleTimeout)
	defer cancel()
	if err := s.s3.DeleteObject(cleanupCtx, bucket, stagingKey); err != nil {
		s.logger.ErrorContext(cleanupCtx, "Failed to delete unload staging object; reconciliation will retry", logging.WithError(err))
		return
	}
	if _, err := s.repo.ClearUnloadStagingObject(cleanupCtx, export.UnloadStagingCleanup{
		UnloadID: unload.ID, Bucket: bucket, Key: stagingKey, LeaseToken: unload.LeaseToken,
	}); err != nil {
		s.logger.ErrorContext(cleanupCtx, "Failed to clear unload staging cleanup state", logging.WithError(err))
	}
}

func (s *Service) finalizeCommittedPublication(ctx context.Context, publication export.UnloadPublicationCleanup) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), unloadSettleTimeout)
	defer cancel()
	if _, err := s.repo.ClearUnloadPublicationObject(cleanupCtx, publication); err != nil {
		s.logger.ErrorContext(cleanupCtx, "Failed to clear unload publication state; reconciliation will retry", logging.WithError(err))
	}
}

// ReconcileObjects settles what export attempts left behind, until nothing is
// due. River runs it periodically, one run at a time; an attempt settles its own
// request's leftovers itself, and the two may meet on a record harmlessly,
// because deleting is idempotent and every record is cleared only while it
// still names the same object.
//
// It first fails requests abandoned in progress (see UnloadAbandonedAfter), so
// their objects are settled in the same run. A staging object is deleted once
// the attempt that wrote it no longer holds its request. A publication is
// confirmed if the request completed with it and deleted otherwise. An object
// that cannot be settled is retried after a delay, and only the bookkeeping
// that failed is returned as an error.
func (s *Service) ReconcileObjects(ctx context.Context) error {
	abandonedErr := s.failAbandonedUnloads(ctx)
	publicationErr := s.reconcilePublications(ctx)
	stagingErr := s.reconcileStaging(ctx)
	return errors.Join(abandonedErr, publicationErr, stagingErr)
}

func (s *Service) failAbandonedUnloads(ctx context.Context) error {
	ids, err := s.repo.FailAbandonedUnloads(
		ctx, UnloadAbandonedAfter, UnloadAbandonedDiagnostic, s.queue.EnqueueFailureNotificationTx,
	)
	if err != nil {
		return fmt.Errorf("fail abandoned unloads: %w", err)
	}
	for _, id := range ids {
		s.logger.WarnContext(ctx, "Failed an unload request abandoned in progress", slog.Int64("unload_id", id))
	}
	return nil
}

func (s *Service) reconcilePublications(ctx context.Context) error {
	for {
		cleanup, err := s.repo.NextUnloadPublicationCleanup(ctx)
		if errors.Is(err, export.ErrNoPendingWork) {
			return nil
		}
		if err != nil {
			return err
		}
		// A failure to reconcile is logged and retried later.
		if err = s.settlePublication(ctx, cleanup); errors.Is(err, errCleanupBookkeeping) {
			return err
		}
	}
}

func (s *Service) reconcileStaging(ctx context.Context) error {
	for {
		cleanup, err := s.repo.NextUnloadStagingCleanup(ctx)
		if errors.Is(err, export.ErrNoPendingWork) {
			return nil
		}
		if err != nil {
			return err
		}
		if err = s.settleStaging(ctx, cleanup); err != nil {
			if errors.Is(err, errCleanupBookkeeping) {
				return err
			}
			s.logger.WarnContext(
				ctx,
				"Stale unload staging object was not deleted; reconciliation will retry",
				slog.Int64("unload_id", cleanup.UnloadID),
				logging.WithError(err),
			)
		}
	}
}

// settleStaging deletes a staging object nobody will finish and forgets it. A
// delete that fails is recorded with its retry time and returned.
func (s *Service) settleStaging(ctx context.Context, cleanup export.UnloadStagingCleanup) error {
	if err := s.s3.DeleteObject(ctx, cleanup.Bucket, cleanup.Key); err != nil {
		if failErr := s.repo.FailUnloadStagingCleanup(ctx, cleanup, err, UnloadStagingCleanupRetryDelay); failErr != nil {
			return fmt.Errorf("%w: %w", errCleanupBookkeeping, errors.Join(err, failErr))
		}
		return fmt.Errorf("delete unload staging object: %w", err)
	}
	if _, err := s.repo.ClearUnloadStagingObject(ctx, cleanup); err != nil {
		return fmt.Errorf("%w: %w", errCleanupBookkeeping, err)
	}
	return nil
}

// settlePublication confirms or deletes a publication and forgets it. A failure
// is logged and recorded with its retry time, and returned.
func (s *Service) settlePublication(ctx context.Context, cleanup export.UnloadPublicationCleanup) error {
	if err := s.reconcileUnloadPublication(ctx, cleanup); err != nil {
		attempts := cleanup.Attempts + 1
		retryDelay := unloadPublicationCleanupRetryDelay(attempts)
		failure, failErr := s.repo.FailUnloadPublicationCleanup(ctx, cleanup, err, retryDelay)
		if failErr != nil {
			failure = export.UnloadPublicationFailure{Attempts: attempts, NextRetryAt: time.Now().Add(retryDelay)}
		}
		logUnloadPublicationReconciliationFailure(ctx, s.logger, cleanup, failure, err)
		if failErr != nil {
			return fmt.Errorf("%w for unload %d: %w", errCleanupBookkeeping, cleanup.UnloadID, failErr)
		}
		return err
	}
	if _, err := s.repo.CompleteUnloadPublicationCleanup(ctx, cleanup); err != nil {
		return fmt.Errorf("%w: %w", errCleanupBookkeeping, err)
	}
	return nil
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
