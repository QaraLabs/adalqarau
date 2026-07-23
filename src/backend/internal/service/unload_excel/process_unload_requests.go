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

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	modelcontract "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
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
			if errors.Is(err, pgx.ErrNoRows) {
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
		if errors.Is(err, pgx.ErrNoRows) {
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
		if errors.Is(err, pgx.ErrNoRows) {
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
	contractDiffRequest := unload.Request
	contractDiffRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	source := func(ctx context.Context, yield func([]analysis.ContractDiff) error) error {
		return streamLimitedKeysetExportBatches(ctx, contractDiffRequest, s.contractDiff.ListExportBatch, func(item analysis.ContractDiff) int64 { return item.ID }, yield)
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
	baseRequest := unload.Request
	baseRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	source := func(ctx context.Context, yield func([]analysis.CustomerSupplierPair) error) error {
		return streamLimitedKeysetExportBatches(ctx, baseRequest, s.customerSupplierPair.ListExportBatch, func(item analysis.CustomerSupplierPair) int64 { return item.ID }, yield)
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
	problematicContractsRequest := unload.Request
	problematicContractsRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	source := func(ctx context.Context, yield func([]analysis.ProblematicContract) error) error {
		return streamLimitedKeysetExportBatches(ctx, problematicContractsRequest, s.problematicContracts.ListExportBatch, func(item analysis.ProblematicContract) int64 { return item.ID }, yield)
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
	if s.allIndicatorsTxSource == nil || s.allIndicatorsQueries == nil {
		return excel.AllIndicatorsSources{}, nil, errors.New("all-indicators snapshot is not configured")
	}
	if s.contractDiff == nil || s.customerSupplierPair == nil || s.problematicContracts == nil ||
		s.dumpingContracts == nil || s.minimalDumpingContracts == nil || s.contract == nil {
		return excel.AllIndicatorsSources{}, nil, errors.New("all-indicators services are not configured")
	}
	if s.allIndicatorsDeadline <= 0 {
		return excel.AllIndicatorsSources{}, nil, errors.New("all-indicators snapshot deadline is not configured")
	}
	snapshotCtx, cancelSnapshot := context.WithTimeout(ctx, s.allIndicatorsDeadline)
	tx, err := s.allIndicatorsTxSource.BeginTx(snapshotCtx, pgx.TxOptions{
		IsoLevel:   pgx.RepeatableRead,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		cancelSnapshot()
		return excel.AllIndicatorsSources{}, nil, fmt.Errorf("begin all-indicators snapshot: %w", err)
	}
	queries := s.allIndicatorsQueries(tx)
	deadlineMillis := s.allIndicatorsDeadline.Milliseconds()
	if err = queries.SetAllIndicatorsSnapshotStatementTimeout(snapshotCtx, strconv.FormatInt(deadlineMillis, 10)+"ms"); err != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		rollbackErr := tx.Rollback(cleanupCtx)
		cancelSnapshot()
		return excel.AllIndicatorsSources{}, nil, errors.Join(fmt.Errorf("set all-indicators transaction timeout: %w", err), rollbackErr)
	}

	var (
		closeOnce sync.Once
		closeErr  error
	)
	closeSnapshot := func() error {
		closeOnce.Do(func() {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			closeErr = tx.Rollback(cleanupCtx)
			cancelSnapshot()
			if errors.Is(closeErr, pgx.ErrTxClosed) {
				closeErr = nil
			}
		})
		return closeErr
	}

	snapshot := *s
	snapshot.contractDiff = s.contractDiff.WithQueriesForExport(queries)
	snapshot.customerSupplierPair = s.customerSupplierPair.WithQueriesForExport(queries)
	snapshot.problematicContracts = s.problematicContracts.WithQueriesForExport(queries)
	snapshot.dumpingContracts = s.dumpingContracts.WithQueriesForExport(queries)
	snapshot.minimalDumpingContracts = s.minimalDumpingContracts.WithQueriesForExport(queries)
	snapshot.contract = s.contract.WithQueriesForExport(queries)

	return snapshot.allIndicatorsSourcesWithContext(requests, snapshotCtx), closeSnapshot, nil
}

func (s *Service) allIndicatorsSourcesWithContext(requests allIndicatorsRequests, snapshotCtx context.Context) excel.AllIndicatorsSources {
	useContext := func(ctx context.Context) context.Context {
		if snapshotCtx != nil {
			return snapshotCtx
		}
		return ctx
	}
	return excel.AllIndicatorsSources{
		ContractDiffs: func(ctx context.Context, yield func([]analysis.ContractDiff) error) error {
			return streamKeysetExportBatches(useContext(ctx), requests.contractDiff, s.contractDiff.ListExportBatch, func(item analysis.ContractDiff) int64 { return item.ID }, yield)
		},
		CustomerSupplierPairs: func(ctx context.Context, yield func([]analysis.CustomerSupplierPair) error) error {
			return streamKeysetExportBatches(useContext(ctx), requests.pair, s.customerSupplierPair.ListExportBatch, func(item analysis.CustomerSupplierPair) int64 { return item.ID }, yield)
		},
		ProblematicContracts: func(ctx context.Context, yield func([]analysis.ProblematicContract) error) error {
			return streamKeysetExportBatches(useContext(ctx), requests.problematic, s.problematicContracts.ListExportBatch, func(item analysis.ProblematicContract) int64 { return item.ID }, yield)
		},
		DumpingContracts: func(ctx context.Context, yield func([]analysis.DumpingContract) error) error {
			return streamKeysetExportBatches(useContext(ctx), requests.dumping, s.dumpingContracts.ListExportBatch, func(item analysis.DumpingContract) int64 { return item.ID }, yield)
		},
		MinimalDumpingContracts: func(ctx context.Context, yield func([]analysis.MinimalDumpingContract) error) error {
			return streamKeysetExportBatches(useContext(ctx), requests.minimalDumping, s.minimalDumpingContracts.ListExportBatch, func(item analysis.MinimalDumpingContract) int64 { return item.ID }, yield)
		},
		Contracts: func(ctx context.Context, yield func([]modelcontract.Contract) error) error {
			return s.streamContractExportBatches(useContext(ctx), requests.base, yield)
		},
		ContractPayments: func(ctx context.Context, yield func([]modelcontract.Payment) error) error {
			return s.streamContractPaymentExportBatches(useContext(ctx), requests.base, yield)
		},
	}
}

func planAllIndicatorsRequests(base export.GetIndicatorFilter) allIndicatorsRequests {
	base.Hidden = true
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

func (s *Service) streamContractExportBatches(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	yield func([]modelcontract.Contract) error,
) error {
	var afterID int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, err := s.contract.ListContractsExportBatch(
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

func (s *Service) streamContractPaymentExportBatches(
	ctx context.Context,
	filter export.GetIndicatorFilter,
	yield func([]modelcontract.Payment) error,
) error {
	var afterContractID int64
	afterPayDate := "-infinity"
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		batch, err := s.contract.ListContractPaymentsExportBatch(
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
	dumpingContractsRequest := unload.Request
	dumpingContractsRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	source := func(ctx context.Context, yield func([]analysis.DumpingContract) error) error {
		return streamLimitedKeysetExportBatches(ctx, dumpingContractsRequest, s.dumpingContracts.ListExportBatch, func(item analysis.DumpingContract) int64 { return item.ID }, yield)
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
	minimalDumpingContractsRequest := unload.Request
	minimalDumpingContractsRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	source := func(ctx context.Context, yield func([]analysis.MinimalDumpingContract) error) error {
		return streamLimitedKeysetExportBatches(ctx, minimalDumpingContractsRequest, s.minimalDumpingContracts.ListExportBatch, func(item analysis.MinimalDumpingContract) int64 { return item.ID }, yield)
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
	baseRequest := unload.Request
	baseRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	participantCount := baseRequest.ParticipantCount
	if participantCount == 0 {
		participantCount = 2
	}
	source := func(ctx context.Context, yield func([]analysis.FrequentCobidder) error) error {
		return streamLimitedKeysetExportBatches(ctx, baseRequest, s.frequentCobidders.ListExportBatch, func(item analysis.FrequentCobidder) int64 { return item.ID }, yield)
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
	// Build params from unload request
	params := serviceanomalousprices.GetParams{
		Page:  1,
		Limit: unloadMaxExportRows,
	}

	if unload.Request.Year != 0 {
		year := int(unload.Request.Year)
		params.Year = &year
	}

	// Handle search by SearchText fields
	switch {
	case unload.Request.SearchText.Customer != "":
		params.Search = &unload.Request.SearchText.Customer
		variant := "CUSTOMER"
		params.SearchVariant = &variant
	case unload.Request.SearchText.Supplier != "":
		params.Search = &unload.Request.SearchText.Supplier
		variant := "SUPPLIER"
		params.SearchVariant = &variant
	case unload.Request.SearchText.ID != "":
		params.Search = &unload.Request.SearchText.ID
		variant := "ID"
		params.SearchVariant = &variant
	}

	// Status: 0 = ALL (get all statuses for export)
	allStatus := 0
	params.Status = &allStatus
	for _, regionID := range unload.Request.Regions.ToInt32s() {
		params.Regions = append(params.Regions, int(regionID))
	}

	source := func(ctx context.Context, yield func([]serviceanomalousprices.AnomalousPrice) error) error {
		return streamKeysetExportBatches(ctx, export.GetIndicatorFilter{},
			func(ctx context.Context, _ export.GetIndicatorFilter, afterID int64, limit int32) ([]serviceanomalousprices.AnomalousPrice, error) {
				return s.anomalousPrices.ListExportBatch(ctx, params, afterID, limit)
			}, func(item serviceanomalousprices.AnomalousPrice) int64 { return item.ID }, limitBatchSourceRows(unloadMaxExportRows, yield))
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

func (s *Service) handleContractFragmentation(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	request := unload.Request
	request.SortCriteria = []string{}

	source := func(ctx context.Context, yield func([]analysis.ContractFragmentation) error) error {
		return streamLimitedKeysetExportBatches(ctx, request, s.contractFragmentation.ListExportBatch, func(item analysis.ContractFragmentation) int64 { return item.ID }, yield)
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
	allowedRegionIDs := make([]int64, 0, len(unload.Request.Regions))
	for _, regionID := range unload.Request.Regions.ToInt32s() {
		allowedRegionIDs = append(allowedRegionIDs, int64(regionID))
	}
	source := func(ctx context.Context, yield func([]suspicious_contracts.Contract) error) error {
		return streamKeysetExportBatches(ctx, export.GetIndicatorFilter{},
			func(ctx context.Context, _ export.GetIndicatorFilter, afterID int64, limit int32) ([]suspicious_contracts.Contract, error) {
				return s.suspiciousContracts.ListExportBatch(ctx, allowedRegionIDs, afterID, limit)
			}, func(item suspicious_contracts.Contract) int64 { return item.ContractID }, limitBatchSourceRows(unloadMaxExportRows, yield))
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
