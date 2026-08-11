package unloadexcel

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/auth"
	modelcontract "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	indicatormodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/indicator"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	serviceanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const unloadMaxExportRows = 1000000

var (
	errUnloadLeaseLost             = errors.New("unload lease was lost")
	errCommittedPublicationMissing = errors.New("committed unload publication object is missing")
)

func (s *Service) ProcessUnloadRequests(ctx context.Context) error {
	const op = "unload_excel.Service.ProcessUnloadRequests"

	processed, err := s.ProcessUnloadRequestsOnce(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if processed > 0 {
		logger.Info(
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
		logger.Error(ctx, "Unload publication reconciliation failed", logger.WithError(publicationCleanupErr))
	}
	stagingProcessed, stagingCleanupErr := s.ProcessUnloadStagingCleanupOnce(ctx)
	processed += stagingProcessed
	if stagingCleanupErr != nil {
		logger.Error(ctx, "Stale unload staging cleanup failed", logger.WithError(stagingCleanupErr))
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
				logger.Info(ctx, "No more unload requests to process", slog.String("operation", op))
				break
			}
			return processed, fmt.Errorf("%s: claim next unload request: %w", op, err)
		}

		if err = s.ProcessSingleUnloadRequest(ctx, unload); err != nil {
			logger.Error(
				ctx,
				"Process unload request",
				slog.String("operation", op),
				logger.WithError(err),
				"unload_id",
				unload.ID,
			)
			processed++
			continue
		}

		logger.Info(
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
		logger.Error(
			ctx,
			"Unload creation notification processing failed",
			slog.String("operation", op),
			logger.WithError(notificationErr),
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
	if unload.E2ERunID != "" {
		if unload.CreatedByUserID <= 0 {
			return fmt.Errorf("%s: e2e provenance has no principal", op)
		}
		ctx = context_info.SetE2EProvenance(ctx, unload.CreatedByUserID, unload.E2ERunID)
		if s.e2eRunLeaseManager == nil {
			return fmt.Errorf("%s: e2e lifecycle manager is not configured", op)
		}
		release, err := s.e2eRunLeaseManager.Acquire(
			ctx,
			unload.CreatedByUserID,
			unload.E2ERunID,
			"unload_excel_worker",
		)
		if err != nil {
			return fmt.Errorf("%s: acquire e2e run lease: %w", op, err)
		}
		defer func() {
			if releaseErr := release(); releaseErr != nil {
				logger.Error(ctx, "Failed to release E2E unload lease", logger.WithError(releaseErr))
			}
		}()
	}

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
				logger.Error(spoolCtx, "Failed to release export spool", logger.WithError(releaseErr))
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

	logger.Info(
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
		logger.Error(ctx, "Failed to persist unload failure", logger.WithError(err))
		return
	}
	if !changed || status != export.UnloadStatusFailed {
		return
	}

	unload.Status = export.UnloadStatusFailed
	if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
		logger.Error(
			ctx,
			"Failed to send personal telegram notification for unload failure",
			logger.WithError(notifyErr),
		)
	}
}

func (s *Service) generateExcelFile(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	if key := protectedExportIndicatorKey(unload.Indicator); key != "" {
		if s.riskIndicators == nil {
			return nil, "", fmt.Errorf("protected export access source is not configured")
		}
		flags, accessErr := s.riskIndicators.CheckAccessFlags(ctx, []int32{int32(auth.UserRoleAdmin)})
		if accessErr != nil {
			return nil, "", fmt.Errorf("check protected export access: %w", accessErr)
		}
		allowed := false
		for _, flag := range flags {
			if flag.Indicator == key && flag.Enabled && flag.Accessible {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, "", fmt.Errorf("protected export indicator %q is disabled", key)
		}
	}
	if _, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey); err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}

	var (
		reader   *io.PipeReader
		fileName string
		err      error
	)
	switch unload.Indicator {
	case export.IndicatorContractDiff:
		reader, fileName, err = s.handleContractDiff(ctx, unload)
	case export.IndicatorCustomerSupplierPairs:
		reader, fileName, err = s.handleCustomerSupplierPairs(ctx, unload)
	case export.IndicatorProblematicContracts:
		reader, fileName, err = s.handleProblematicContracts(ctx, unload)
	case export.IndicatorAllIndicators:
		reader, fileName, err = s.handlerAllIndicators(ctx, unload)
	case export.IndicatorDumpingContracts:
		reader, fileName, err = s.handleDumpingContracts(ctx, unload)
	case export.IndicatorMinimalDumpingContracts:
		reader, fileName, err = s.handleMinimalDumpingContracts(ctx, unload)
	case export.IndicatorFrequentCobidders:
		reader, fileName, err = s.handleFrequentCobidders(ctx, unload)
	case export.IndicatorAnomalousPrices:
		reader, fileName, err = s.handleAnomalousPrices(ctx, unload)
	case export.IndicatorContractFragmentation:
		reader, fileName, err = s.handleContractFragmentation(ctx, unload)
	case export.IndicatorSuspiciousContracts:
		reader, fileName, err = s.handleSuspiciousContracts(ctx, unload)
	case export.IndicatorSeasonalYearEndSpike:
		reader, fileName, err = s.handleSeasonalYearEndSpikes(ctx, unload)
	case export.IndicatorDuplicatePlanCosts:
		reader, fileName, err = s.handleDuplicatePlanCosts(ctx, unload)
	case export.IndicatorUnitQuantityAnomalies:
		reader, fileName, err = s.handleUnitQuantityAnomalies(ctx, unload)
	case export.IndicatorDirectAwardConcentration:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "direct_award_concentration")
	case export.IndicatorRepeatedNeed:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "repeated_need")
	case export.IndicatorMultiSupplierFragmentation:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "multi_supplier_fragmentation")
	case export.IndicatorPaymentWithoutAct:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "payment_without_act")
	case export.IndicatorSharedSupplierContacts:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "shared_supplier_contacts")
	case export.IndicatorAnomalousPrepayment:
		reader, fileName, err = s.handleRoadmapIndicator(ctx, unload, "anomalous_prepayment")
	case export.IndicatorUnknown:
		return nil, "", fmt.Errorf("unknown indicator: %v", unload.Indicator)
	default:
		return nil, "", fmt.Errorf("unknown indicator: %v", unload.Indicator)
	}

	return reader, fileName, err
}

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
	finalKey := fileName
	if unload.E2ERunID != "" {
		finalKey = path.Join("e2e", unload.E2ERunID, "unloads", fileName)
	}
	leaseHash := sha256.Sum256([]byte(unload.LeaseToken))
	publicationToken := hex.EncodeToString(leaseHash[:])
	stagingKey := path.Join(path.Dir(finalKey), ".staging", fmt.Sprintf("%s-%x", path.Base(finalKey), leaseHash[:16]))
	if unload.E2ERunID != "" {
		if err := s.repo.TrackE2EObject(ctx, unload.E2ERunID, bucket, stagingKey); err != nil {
			return fmt.Errorf("track e2e staging object: %w", err)
		}
	}
	if err := s.repo.RecordUnloadStagingObject(ctx, unload.ID, bucket, stagingKey, s.workerID, unload.LeaseToken); err != nil {
		return fmt.Errorf("persist unload staging object: %w", err)
	}
	defer s.deleteStagingObject(unload, bucket, stagingKey)
	_, err := s.s3.UploadObject(
		ctx,
		bucket,
		stagingKey,
		reader,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	if err != nil {
		return fmt.Errorf("upload staging file to S3: %w", err)
	}
	if unload.E2ERunID != "" {
		if err = s.repo.MarkE2EObjectUploaded(ctx, unload.E2ERunID, bucket, stagingKey); err != nil {
			return fmt.Errorf("finalize e2e staging object: %w", err)
		}
		if err = s.repo.TrackE2EObject(ctx, unload.E2ERunID, bucket, finalKey); err != nil {
			return fmt.Errorf("track e2e final object: %w", err)
		}
	}

	url, err := s.s3.GetPermanentFileURL(bucket, finalKey)
	if err != nil {
		return fmt.Errorf("get permanent file URL: %w", err)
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

	guard, _ := ctx.Value(unloadLeaseGuardKey{}).(*sync.RWMutex)
	if guard != nil {
		guard.Lock()
	}
	changed, err := s.repo.PublishUnload(
		ctx,
		unload.ID,
		url,
		s.workerID,
		unload.LeaseToken,
		UnloadLeaseDuration,
		func(publishCtx context.Context) error {
			return s.s3.PublishObject(publishCtx, bucket, stagingKey, finalKey)
		},
	)
	if guard != nil {
		guard.Unlock()
	}
	if err != nil {
		return fmt.Errorf("publish and complete unload: %w", err)
	}
	if !changed {
		return errors.New("unload lease was lost before publication")
	}
	s.finalizeCommittedPublication(unload, finalKey, publicationToken)
	if unload.E2ERunID != "" {
		if err = s.repo.MarkE2EObjectUploaded(ctx, unload.E2ERunID, bucket, finalKey); err != nil {
			logger.Error(ctx, "Failed to finalize E2E unload object tracking", logger.WithError(err))
		}
	}

	unload.Status = export.UnloadStatusCompleted
	unload.URL = url

	// Send notification to general channel
	if notifyErr := s.telegram.NotifyUnloadCompleted(ctx, unload); notifyErr != nil {
		logger.Error(
			ctx,
			"Failed to send telegram notification for unload completion",
			logger.WithError(notifyErr),
		)
	}

	// Send personal notification to user
	if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
		logger.Error(
			ctx,
			"Failed to send personal telegram notification for unload completion",
			logger.WithError(notifyErr),
		)
	}

	return nil
}

func (s *Service) deleteStagingObject(unload export.Unload, bucket, stagingKey string) {
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.s3.DeleteObject(cleanupCtx, bucket, stagingKey); err != nil {
		logger.Error(cleanupCtx, "Failed to delete unload staging object; durable cleanup will retry", logger.WithError(err))
		return
	}
	if err := s.repo.ClearUnloadStagingObject(cleanupCtx, unload.ID, stagingKey, s.workerID, unload.LeaseToken); err != nil {
		logger.Error(cleanupCtx, "Failed to clear unload staging cleanup state", logger.WithError(err))
	}
}

func (s *Service) finalizeCommittedPublication(unload export.Unload, key, publicationToken string) {
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.repo.ClearUnloadPublicationObject(
		cleanupCtx,
		unload.ID,
		key,
		publicationToken,
		s.workerID,
		unload.LeaseToken,
	); err != nil {
		logger.Error(cleanupCtx, "Failed to clear unload publication state; durable cleanup will retry", logger.WithError(err))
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
			logUnloadPublicationReconciliationFailure(ctx, cleanup, failure, err)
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
	logger.Error(
		ctx,
		"Unload publication reconciliation failed",
		slog.String("operation", "unload_excel.Service.ProcessUnloadPublicationCleanupOnce"),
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

func (s *Service) handleContractDiff(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := func(ctx context.Context, yield func([]analysis.ContractDiff) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, s.contractDiff.GetContractDiffs, yield)
	}
	reader, err := excel.GenerateContractDiffBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for contract diffs: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleCustomerSupplierPairs(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := func(ctx context.Context, yield func([]analysis.CustomerSupplierPair) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, s.customerSupplierPair.GetCustomerSupplierPairs, yield)
	}
	reader, err := excel.GenerateCustomerSupplierPairBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for pairs: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleProblematicContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := func(ctx context.Context, yield func([]analysis.ProblematicContract) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, s.problematicContracts.GetProblematicContracts, yield)
	}
	reader, err := excel.GenerateProblematicContractBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for problematic contracts: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

type allIndicatorsRequests struct {
	base           export.GetIndicatorFilter
	contractDiff   export.GetIndicatorFilter
	pair           export.GetIndicatorFilter
	problematic    export.GetIndicatorFilter
	dumping        export.GetIndicatorFilter
	minimalDumping export.GetIndicatorFilter
}

func (s *Service) handlerAllIndicators(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	requests := planAllIndicatorsRequests(unload.Request)
	sources := excel.AllIndicatorsSources{
		Open: func(ctx context.Context) (excel.AllIndicatorsSources, func() error, error) {
			return s.openAllIndicatorsSources(ctx, requests)
		},
		SpoolBudget: s.allIndicatorsSpool,
	}

	reader, err := excel.GenerateAllIndicatorsExcelStream(ctx, sources)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for all indicators: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		_ = reader.Close()
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) openAllIndicatorsSources(
	ctx context.Context,
	requests allIndicatorsRequests,
) (excel.AllIndicatorsSources, func() error, error) {
	if s.openAllIndicatorsSnapshot == nil {
		return excel.AllIndicatorsSources{}, nil, errors.New("all-indicators snapshot is not configured")
	}
	snapshot, err := s.openAllIndicatorsSnapshot(ctx, s.allIndicatorsDeadline)
	if err != nil {
		return excel.AllIndicatorsSources{}, nil, err
	}
	return allIndicatorsSources(snapshot, requests), snapshot.Close, nil
}

func allIndicatorsSources(snapshot AllIndicatorsSnapshot, requests allIndicatorsRequests) excel.AllIndicatorsSources {
	return excel.AllIndicatorsSources{
		ContractDiffs: func(ctx context.Context, yield func([]analysis.ContractDiff) error) error {
			return streamKeysetExportBatches(ctx, requests.contractDiff, snapshot.ListContractDiffs, func(item analysis.ContractDiff) int64 { return item.ID }, yield)
		},
		CustomerSupplierPairs: func(ctx context.Context, yield func([]analysis.CustomerSupplierPair) error) error {
			return streamKeysetExportBatches(ctx, requests.pair, snapshot.ListCustomerSupplierPairs, func(item analysis.CustomerSupplierPair) int64 { return item.ID }, yield)
		},
		ProblematicContracts: func(ctx context.Context, yield func([]analysis.ProblematicContract) error) error {
			return streamKeysetExportBatches(ctx, requests.problematic, snapshot.ListProblematicContracts, func(item analysis.ProblematicContract) int64 { return item.ID }, yield)
		},
		DumpingContracts: func(ctx context.Context, yield func([]analysis.DumpingContract) error) error {
			return streamKeysetExportBatches(ctx, requests.dumping, snapshot.ListDumpingContracts, func(item analysis.DumpingContract) int64 { return item.ID }, yield)
		},
		MinimalDumpingContracts: func(ctx context.Context, yield func([]analysis.MinimalDumpingContract) error) error {
			return streamKeysetExportBatches(ctx, requests.minimalDumping, snapshot.ListMinimalDumpingContracts, func(item analysis.MinimalDumpingContract) int64 { return item.ID }, yield)
		},
		Contracts: func(ctx context.Context, yield func([]modelcontract.Contract) error) error {
			return streamContractExportBatches(ctx, requests.base, snapshot.ListContracts, yield)
		},
		ContractPayments: func(ctx context.Context, yield func([]modelcontract.Payment) error) error {
			return streamContractPaymentExportBatches(ctx, requests.base, snapshot.ListContractPayments, yield)
		},
	}
}

func planAllIndicatorsRequests(base export.GetIndicatorFilter) allIndicatorsRequests {
	withoutSort := base
	withoutSort.SortCriteria = []string{}

	return allIndicatorsRequests{
		base:           base,
		contractDiff:   withoutSort,
		pair:           withoutSort,
		problematic:    withoutSort,
		dumping:        withoutSort,
		minimalDumping: withoutSort,
	}
}

const allIndicatorsExportBatchSize int32 = 4000

var errExportRowLimitReached = errors.New("export row limit reached")

func limitBatchSourceRows[T any](maxRows int, yield func([]T) error) func([]T) error {
	remaining := maxRows
	return func(batch []T) error {
		if len(batch) > remaining {
			batch = batch[:remaining]
		}
		if len(batch) > 0 {
			if err := yield(batch); err != nil {
				return err
			}
			remaining -= len(batch)
		}
		if remaining == 0 {
			return errExportRowLimitReached
		}
		return nil
	}
}

func streamLimitedKeysetExportBatches[T any](
	ctx context.Context,
	filter export.GetIndicatorFilter,
	fetch func(context.Context, export.GetIndicatorFilter, int64, int32) ([]T, error),
	cursor func(T) int64,
	yield func([]T) error,
) error {
	skip := int64(filter.Offset)
	remaining := int64(filter.Limit)
	if filter.IsFetchAll {
		skip = 0
		remaining = unloadMaxExportRows
	}
	if remaining <= 0 {
		return nil
	}
	return streamKeysetExportBatches(ctx, filter, fetch, cursor, func(batch []T) error {
		if skip >= int64(len(batch)) {
			skip -= int64(len(batch))
			return nil
		}
		batch = batch[skip:]
		skip = 0
		if int64(len(batch)) > remaining {
			batch = batch[:remaining]
		}
		if len(batch) > 0 {
			if err := yield(batch); err != nil {
				return err
			}
			remaining -= int64(len(batch))
		}
		if remaining == 0 {
			return errExportRowLimitReached
		}
		return nil
	})
}

func streamSortedOffsetExportBatches[T any](
	ctx context.Context,
	filter export.GetIndicatorFilter,
	fetch func(context.Context, export.GetIndicatorFilter) ([]T, int, error),
	yield func([]T) error,
) error {
	// ponytail: offset paging preserves list sort; add composite cursors only if large exports regress.
	remaining := int64(filter.Limit)
	if filter.IsFetchAll {
		filter.Offset = 0
		remaining = unloadMaxExportRows
	}
	if remaining <= 0 {
		return nil
	}
	filter.IsFetchAll = false
	filter.Limit = allIndicatorsExportBatchSize
	for remaining > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, _, err := fetch(ctx, filter)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		if int64(len(batch)) > remaining {
			batch = batch[:remaining]
		}
		if err = yield(batch); err != nil {
			return err
		}
		remaining -= int64(len(batch))
		filter.Offset += int32(len(batch))
		if len(batch) < int(filter.Limit) {
			return nil
		}
	}
	return nil
}

func streamKeysetExportBatches[T any](
	ctx context.Context,
	filter export.GetIndicatorFilter,
	fetch func(context.Context, export.GetIndicatorFilter, int64, int32) ([]T, error),
	cursor func(T) int64,
	yield func([]T) error,
) error {
	var afterID int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, err := fetch(ctx, filter, afterID, allIndicatorsExportBatchSize)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		if len(batch) > int(allIndicatorsExportBatchSize) {
			return fmt.Errorf("export query returned %d rows, batch limit is %d", len(batch), allIndicatorsExportBatchSize)
		}
		next := cursor(batch[len(batch)-1])
		if next == afterID {
			return fmt.Errorf("export keyset cursor did not advance from %d", afterID)
		}
		if err = yield(batch); err != nil {
			if errors.Is(err, errExportRowLimitReached) {
				return nil
			}
			return err
		}
		afterID = next
		if len(batch) < int(allIndicatorsExportBatchSize) {
			return nil
		}
	}
}

func streamContractExportBatches(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	fetch func(context.Context, export.GetIndicatorFilter, int64, int32) ([]modelcontract.Contract, error),
	yield func([]modelcontract.Contract) error,
) error {
	var afterID int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, err := fetch(
			ctx,
			filter,
			afterID,
			allIndicatorsExportBatchSize,
		)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		if len(batch) > int(allIndicatorsExportBatchSize) {
			return fmt.Errorf("contract export query returned %d rows, batch limit is %d", len(batch), allIndicatorsExportBatchSize)
		}
		if err = yield(batch); err != nil {
			return err
		}
		afterID = batch[len(batch)-1].ID
		if len(batch) < int(allIndicatorsExportBatchSize) {
			return nil
		}
	}
}

func streamContractPaymentExportBatches(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	fetch func(context.Context, export.GetIndicatorFilter, int64, string, int32) ([]modelcontract.Payment, error),
	yield func([]modelcontract.Payment) error,
) error {
	var afterContractID int64
	afterPayDate := "-infinity"
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, err := fetch(
			ctx,
			filter,
			afterContractID,
			afterPayDate,
			allIndicatorsExportBatchSize,
		)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		if len(batch) > int(allIndicatorsExportBatchSize) {
			return fmt.Errorf("payment export query returned %d rows, batch limit is %d", len(batch), allIndicatorsExportBatchSize)
		}
		if err = yield(batch); err != nil {
			return err
		}
		last := batch[len(batch)-1]
		afterContractID = last.ContractID
		afterPayDate = last.PayDate
		if len(batch) < int(allIndicatorsExportBatchSize) {
			return nil
		}
	}
}

func (s *Service) handleDumpingContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := func(ctx context.Context, yield func([]analysis.DumpingContract) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, s.dumpingContracts.GetDumpingContracts, yield)
	}
	reader, err := excel.GenerateDumpingContractBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for dumping contracts: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleMinimalDumpingContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := func(ctx context.Context, yield func([]analysis.MinimalDumpingContract) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, s.minimalDumpingContracts.GetMinimalDumpingContracts, yield)
	}
	reader, err := excel.GenerateMinimalDumpingContractBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf(
			"generate Excel for minimal dumping contracts: %w",
			err,
		)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleFrequentCobidders(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	participantCount := unload.Request.ParticipantCount
	if participantCount == 0 {
		participantCount = 2
	}
	source := func(ctx context.Context, yield func([]analysis.FrequentCobidder) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, s.frequentCobidders.GetFrequentCobidders, yield)
	}
	reader, err := excel.GenerateFrequentCobidderBatchesExcelStream(ctx, participantCount, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for frequent cobidders: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleAnomalousPrices(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := func(ctx context.Context, yield func([]serviceanomalousprices.AnomalousPrice) error) error {
		if !unload.Request.IsFetchAll {
			prices, _, err := s.anomalousPrices.GetAnomalousPricesForExport(
				ctx,
				anomalousExportParams(unload.Request),
			)
			if err != nil || len(prices) == 0 {
				return err
			}
			return yield(prices)
		}
		return streamSortedOffsetExportBatches(ctx, unload.Request,
			func(ctx context.Context, filter export.GetIndicatorFilter) ([]serviceanomalousprices.AnomalousPrice, int, error) {
				params := anomalousExportParams(filter)
				return s.anomalousPrices.GetAnomalousPricesForExport(ctx, params)
			}, yield)
	}
	reader, err := excel.GenerateAnomalousPriceBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for anomalous prices: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func anomalousExportParams(filter export.GetIndicatorFilter) serviceanomalousprices.GetParams {
	limit := filter.Limit
	if limit <= 0 {
		limit = allIndicatorsExportBatchSize
	}
	params := serviceanomalousprices.GetParams{
		Page:           int(filter.Offset/limit) + 1,
		Limit:          int(limit),
		Years:          append([]int32(nil), filter.Years...),
		Months:         append([]int32(nil), filter.Months...),
		TradeMethods:   append([]string(nil), filter.TradeMethods...),
		CustomerSearch: filter.SearchText.Customer,
		CustomerBIN:    filter.SearchText.CustomerBIN,
		SupplierSearch: filter.SearchText.Supplier,
		SupplierBIN:    filter.SearchText.SupplierBIN,
		IDSearch:       filter.SearchText.ID,
		ContractID:     filter.SearchText.ContractID,
		Regions:        make([]int, 0, len(filter.Regions)),
		MinDeviation:   filter.MinDeviation,
		MaxDeviation:   filter.MaxDeviation,
	}
	if len(params.Years) == 0 && filter.Year != 0 {
		year := int(filter.Year)
		params.Year = &year
	}
	for _, regionID := range filter.Regions.ToInt32s() {
		params.Regions = append(params.Regions, int(regionID))
	}
	if filter.DeviationType != 0 {
		deviationType := int(filter.DeviationType)
		params.DeviationType = &deviationType
	}
	if filter.TruCode != "" {
		params.TruCode = &filter.TruCode
	}
	if filter.Sort != nil && filter.Sort.GetIndicator() == shared.SortIndicator_SORT_INDICATOR_ANOMALOUS_PRICES {
		sortField := filter.Sort.GetSortField()
		params.SortField = &sortField
		sortOrder := "ASC"
		if filter.Sort.GetSortOrder() == shared.SortOrder_SORT_ORDER_DESC {
			sortOrder = "DESC"
		}
		params.SortOrder = &sortOrder
	}
	return params
}

func (s *Service) handleContractFragmentation(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	source := func(ctx context.Context, yield func([]analysis.ContractFragmentation) error) error {
		return streamSortedOffsetExportBatches(ctx, unload.Request, s.contractFragmentation.GetContractFragmentations, yield)
	}
	reader, err := excel.GenerateContractFragmentationBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for contract fragmentations: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func (s *Service) handleSuspiciousContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	filter := suspiciousExportFilter(unload.Request)
	source := func(ctx context.Context, yield func([]suspicious_contracts.Contract) error) error {
		filter.PageSize = 100
		limitedYield := limitBatchSourceRows(unloadMaxExportRows, yield)
		for filter.Page = 1; ; filter.Page++ {
			items, _, _, _, err := s.suspiciousContracts.ListContracts(ctx, filter)
			if err != nil {
				return err
			}
			if len(items) == 0 {
				return nil
			}
			if err = limitedYield(items); err != nil {
				if errors.Is(err, errExportRowLimitReached) {
					return nil
				}
				return err
			}
			if len(items) < filter.PageSize {
				return nil
			}
		}
	}
	reader, err := excel.GenerateSuspiciousContractBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for suspicious contracts: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}

func suspiciousExportFilter(request export.GetIndicatorFilter) suspicious_contracts.ListFilter {
	filter := suspicious_contracts.ListFilter{
		Years: request.Years, Months: request.Months,
		RegionIDs: request.Regions.ToInt32s(), TradeMethods: request.TradeMethods,
		CustomerName: request.SearchText.Customer, CustomerBIN: request.SearchText.CustomerBIN,
		SupplierName: request.SearchText.Supplier, SupplierBIN: request.SearchText.SupplierBIN,
		ContractID: parseOptionalInt64(firstStringValue(request.SearchText.ContractID, request.SearchText.ID)),
		TenderID:   request.SearchText.TenderID,
		MinScore:   floatToInt(request.MinRiskScore), MaxScore: floatToInt(request.MaxRiskScore),
	}
	filter.SortBy, filter.SortOrder = suspiciousExportSort(request.SortCriteria)
	if len(filter.Years) == 0 && request.Year > 0 {
		filter.Years = []int32{request.Year}
	}
	filter.AllowedRegionIDs = make([]int64, 0, len(request.Regions))
	for _, regionID := range request.Regions.ToInt32s() {
		filter.AllowedRegionIDs = append(filter.AllowedRegionIDs, int64(regionID))
	}
	return filter
}

func suspiciousExportSort(criteria []string) (string, string) {
	if len(criteria) == 0 {
		return "score", "desc"
	}
	criterion := criteria[0]
	sortBy := "score"
	switch {
	case strings.Contains(criterion, "lastUpdateDate"):
		sortBy = "lastUpdateDate"
	case strings.Contains(criterion, "contractSum"):
		sortBy = "contractSum"
	}
	if strings.Contains(strings.ToUpper(criterion), " ASC") {
		return sortBy, "asc"
	}
	return sortBy, "desc"
}

func firstStringValue(values ...string) string {
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return ""
}

func floatToInt(value *float64) *int {
	if value == nil {
		return nil
	}
	converted := int(*value)
	return &converted
}

func (s *Service) handleSeasonalYearEndSpikes(ctx context.Context, unload export.Unload) (*io.PipeReader, string, error) {
	if s.riskIndicators == nil {
		return nil, "", errors.New("risk indicator export source is not configured")
	}
	filter := riskExportFilter(unload.Request, "seasonal")
	source := func(ctx context.Context, yield func([]indicatormodel.SeasonalYearEndSpikeRecord) error) error {
		return streamPagedRiskExport(ctx, filter, s.riskIndicators.ListSeasonal, yield)
	}
	reader, err := excel.GenerateSeasonalYearEndSpikeBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate seasonal year-end spike export: %w", err)
	}
	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	return reader, fileName, err
}

func (s *Service) handleDuplicatePlanCosts(ctx context.Context, unload export.Unload) (*io.PipeReader, string, error) {
	if s.riskIndicators == nil {
		return nil, "", errors.New("risk indicator export source is not configured")
	}
	filter := riskExportFilter(unload.Request, "duplicate")
	source := func(ctx context.Context, yield func([]indicatormodel.DuplicatePlanCost) error) error {
		return streamPagedRiskExport(ctx, filter, s.riskIndicators.ListDuplicate, yield)
	}
	reader, err := excel.GenerateDuplicatePlanCostBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate duplicate plan cost export: %w", err)
	}
	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	return reader, fileName, err
}

func (s *Service) handleUnitQuantityAnomalies(ctx context.Context, unload export.Unload) (*io.PipeReader, string, error) {
	if s.riskIndicators == nil {
		return nil, "", errors.New("risk indicator export source is not configured")
	}
	filter := riskExportFilter(unload.Request, "unit")
	source := func(ctx context.Context, yield func([]indicatormodel.UnitQuantityAnomaly) error) error {
		return streamPagedRiskExport(ctx, filter, s.riskIndicators.ListUnitQuantity, yield)
	}
	reader, err := excel.GenerateUnitQuantityAnomalyBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate unit quantity anomaly export: %w", err)
	}
	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	return reader, fileName, err
}

func (s *Service) handleRoadmapIndicator(ctx context.Context, unload export.Unload, indicator string) (*io.PipeReader, string, error) {
	if s.riskIndicators == nil {
		return nil, "", errors.New("risk indicator export source is not configured")
	}
	filter := riskExportFilter(unload.Request, "")
	source := func(ctx context.Context, yield func([]indicatormodel.RoadmapExportRow) error) error {
		filter.Limit = allIndicatorsExportBatchSize
		for filter.Offset = 0; filter.Offset < unloadMaxExportRows; filter.Offset += filter.Limit {
			rows, err := s.riskIndicators.ListRoadmapExport(ctx, indicator, filter)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				return nil
			}
			if err = yield(rows); err != nil {
				return err
			}
		}
		return nil
	}
	reader, err := excel.GenerateRoadmapIndicatorBatchesExcelStream(ctx, source)
	if err != nil {
		return nil, "", fmt.Errorf("generate roadmap indicator export: %w", err)
	}
	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	return reader, fileName, err
}

func riskExportFilter(filter export.GetIndicatorFilter, indicator string) indicatormodel.RiskListFilter {
	idSearch := optionalString(filter.SearchText.ID)
	years := append([]int32(nil), filter.Years...)
	if len(years) == 0 && filter.Year > 0 {
		years = []int32{filter.Year}
	}
	result := indicatormodel.RiskListFilter{
		Years: years, Months: filter.Months, TradeMethods: filter.TradeMethods,
		RegionIDs: filter.Regions.ToInt32s(), TruCode: optionalString(filter.TruCode),
		CustomerSearch: optionalString(filter.SearchText.Customer), CustomerBIN: optionalString(filter.SearchText.CustomerBIN),
		SupplierSearch: optionalString(filter.SearchText.Supplier), SupplierBIN: optionalString(filter.SearchText.SupplierBIN),
		IDSearch: idSearch, IDSearchID: parseOptionalInt64(filter.SearchText.ID),
		ContractID: optionalString(filter.SearchText.ContractID), TenderID: optionalString(filter.SearchText.TenderID),
	}
	result.SortField, result.SortAsc = riskExportSort(filter.SortCriteria, indicator)
	return result
}

func riskExportSort(criteria []string, indicator string) (*string, *bool) {
	if len(criteria) == 0 {
		return nil, nil
	}
	parts := strings.Fields(criteria[0])
	if len(parts) < 2 {
		return nil, nil
	}
	allowed := map[string]map[string]struct{}{
		"seasonal":  {"ID": {}, "SPIKE_MONTH": {}, "SPIKE_MONTH_SUM": {}, "AVERAGE_MONTH_SUM": {}, "SPIKE_RATIO": {}, "CONTRACT_COUNT": {}},
		"duplicate": {"ID": {}, "REF_ENSTRU_CODE": {}, "DUPLICATE_PRICE": {}, "DUPLICATE_COUNT": {}, "DUPLICATE_SUM": {}},
		"unit":      {"ID": {}, "REF_ENSTRU_CODE": {}, "QUANTITY": {}, "UNIT_PRICE": {}, "GROUP_AVG_UNIT_PRICE": {}, "ZSCORE": {}, "GROUP_SIZE": {}},
	}
	field := parts[0]
	if _, ok := allowed[indicator][field]; !ok {
		return nil, nil
	}
	ascending := strings.EqualFold(parts[1], "ASC")
	return &field, &ascending
}

func streamPagedRiskExport[T any](
	ctx context.Context,
	filter indicatormodel.RiskListFilter,
	fetch func(context.Context, indicatormodel.RiskListFilter) ([]T, int64, error),
	yield func([]T) error,
) error {
	// ponytail: risk lists have no composite cursor; add one only if large sorted exports regress.
	filter.Limit = allIndicatorsExportBatchSize
	for filter.Offset = 0; filter.Offset < unloadMaxExportRows; filter.Offset += filter.Limit {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, _, err := fetch(ctx, filter)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			return nil
		}
		if int64(filter.Offset)+int64(len(batch)) > unloadMaxExportRows {
			batch = batch[:unloadMaxExportRows-int(filter.Offset)]
		}
		if err = yield(batch); err != nil {
			return err
		}
		if len(batch) < int(filter.Limit) {
			return nil
		}
	}
	return nil
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func parseOptionalInt64(value string) *int64 {
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return nil
	}
	return &parsed
}
