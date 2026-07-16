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
	"path"
	"strconv"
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

const unloadMaxExportRows = 1000000 // Named policy for the current in-memory row-slice cap; pagination remains out of scope.

var errUnloadLeaseLost = errors.New("unload lease was lost")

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

	processed := 0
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
		reader, fileName, generateErr := s.generateExcelFile(processCtx, unload)
		if generateErr != nil {
			if reader != nil {
				_ = reader.Close()
			}
			return fmt.Errorf("generate Excel file for unload %d: %w", unload.ID, generateErr)
		}
		return s.uploadAndCompleteUnload(processCtx, unload, reader, fileName)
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
	objectKey := fileName
	if unload.E2ERunID != "" {
		objectKey = path.Join("e2e", unload.E2ERunID, "unloads", fileName)
		if err := s.repo.TrackE2EObject(ctx, unload.E2ERunID, bucket, objectKey); err != nil {
			return fmt.Errorf("track e2e unload object: %w", err)
		}
	}
	// The manager/client retries individual parts; FailUnload retries the durable job.
	// Retrying this consumed stream outside the manager would replay incomplete data.
	key, err := s.s3.UploadObject(
		ctx,
		bucket,
		objectKey,
		reader,
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	if err != nil {
		return fmt.Errorf("upload file to S3: %w", err)
	}
	if unload.E2ERunID != "" {
		if err = s.repo.MarkE2EObjectUploaded(
			ctx,
			unload.E2ERunID,
			bucket,
			objectKey,
		); err != nil {
			return fmt.Errorf("finalize e2e unload object: %w", err)
		}
	}

	url, err := s.s3.GetPermanentFileURL(bucket, key)
	if err != nil {
		return fmt.Errorf("get permanent file URL: %w", err)
	}

	changed, err := s.repo.CompleteUnload(ctx, unload.ID, url, s.workerID, unload.LeaseToken)
	if err != nil {
		return fmt.Errorf("complete unload status: %w", err)
	}
	if !changed {
		return errors.New("unload lease was lost before completion")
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
				ok, err := s.repo.RenewUnloadLease(
					renewCtx,
					unload.ID,
					s.workerID,
					unload.LeaseToken,
					UnloadLeaseDuration,
				)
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

	contractDiffs, _, err := s.contractDiff.GetContractDiffs(ctx, contractDiffRequest)
	if err != nil {
		return nil, "", fmt.Errorf("get contract diffs: %w", err)
	}

	reader, err := excel.GenerateContractDiffExcelStream(ctx, contractDiffs)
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

	pairs, _, pairsErr := s.customerSupplierPair.GetCustomerSupplierPairs(ctx, baseRequest)
	if pairsErr != nil {
		return nil, "", fmt.Errorf("get customer supplier pairs: %w", pairsErr)
	}

	reader, err := excel.GenerateCustomerSupplierPairsExcelStream(ctx, pairs)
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

	problematicContracts, _, err := s.problematicContracts.GetProblematicContracts(
		ctx,
		problematicContractsRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("get problematic contracts: %w", err)
	}

	reader, err := excel.GenerateProblematicContractsExcelStream(ctx, problematicContracts)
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

type allIndicatorsExportData struct {
	contractDiffs           []analysis.ContractDiff
	pairs                   []analysis.CustomerSupplierPair
	problematicContracts    []analysis.ProblematicContract
	dumpingContracts        []analysis.DumpingContract
	minimalDumpingContracts []analysis.MinimalDumpingContract
	contracts               []modelcontract.Contract
	contractPayments        []modelcontract.Payment
}

func (s *Service) handlerAllIndicators(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	data, err := s.loadAllIndicatorsExportData(ctx, planAllIndicatorsRequests(unload.Request))
	if err != nil {
		return nil, "", err
	}

	reader, err := excel.GenerateAllIndicatorsExcelStream(
		ctx,
		data.contractDiffs,
		data.pairs,
		data.problematicContracts,
		data.dumpingContracts,
		data.minimalDumpingContracts,
		data.contracts,
		data.contractPayments,
	)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for all indicators: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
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

func (s *Service) loadAllIndicatorsExportData(
	ctx context.Context,
	requests allIndicatorsRequests,
) (allIndicatorsExportData, error) {
	var data allIndicatorsExportData
	var err error

	data.contractDiffs, _, err = s.contractDiff.GetContractDiffs(ctx, requests.contractDiff)
	if err != nil {
		return data, fmt.Errorf("get contract diffs: %w", err)
	}

	data.pairs, _, err = s.customerSupplierPair.GetCustomerSupplierPairs(ctx, requests.pair)
	if err != nil {
		return data, fmt.Errorf("get customer supplier pairs: %w", err)
	}

	data.problematicContracts, _, err = s.problematicContracts.GetProblematicContracts(
		ctx,
		requests.problematic,
	)
	if err != nil {
		return data, fmt.Errorf("get problematic contracts: %w", err)
	}

	data.dumpingContracts, _, err = s.dumpingContracts.GetDumpingContracts(ctx, requests.dumping)
	if err != nil {
		return data, fmt.Errorf("get dumping contracts: %w", err)
	}

	data.minimalDumpingContracts, _, err = s.minimalDumpingContracts.GetMinimalDumpingContracts(
		ctx,
		requests.minimalDumping,
	)
	if err != nil {
		return data, fmt.Errorf("get minimal dumping contracts: %w", err)
	}

	data.contracts, _, err = s.contract.GetContracts(ctx, requests.base)
	if err != nil {
		return data, fmt.Errorf("get contracts: %w", err)
	}

	data.contractPayments, _, err = s.contract.GetContractPayments(ctx)
	if err != nil {
		return data, fmt.Errorf("get contract payments: %w", err)
	}

	return data, nil
}

func (s *Service) handleDumpingContracts(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	dumpingContractsRequest := unload.Request
	dumpingContractsRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	dumpingContracts, _, err := s.dumpingContracts.GetDumpingContracts(ctx, dumpingContractsRequest)
	if err != nil {
		return nil, "", fmt.Errorf("get dumping contracts: %w", err)
	}

	reader, err := excel.GenerateDumpingContractsExcelStream(ctx, dumpingContracts)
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

	minimalDumpingContracts, _, err := s.minimalDumpingContracts.GetMinimalDumpingContracts(
		ctx,
		minimalDumpingContractsRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("get minimal dumping contracts: %w", err)
	}

	reader, err := excel.GenerateMinimalDumpingContractsExcelStream(ctx, minimalDumpingContracts)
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

	cobidders, _, cobiddersErr := s.frequentCobidders.GetFrequentCobidders(ctx, baseRequest)
	if cobiddersErr != nil {
		return nil, "", fmt.Errorf("get frequent cobidders: %w", cobiddersErr)
	}

	participantCount := baseRequest.ParticipantCount
	if participantCount == 0 {
		participantCount = 2
	}
	reader, err := excel.GenerateFrequentCobiddersExcelStream(ctx, cobidders, participantCount)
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

	prices, _, err := s.anomalousPrices.GetAnomalousPricesForExport(ctx, params)
	if err != nil {
		return nil, "", fmt.Errorf("get anomalous prices: %w", err)
	}

	reader, err := excel.GenerateAnomalousPricesExcelStream(ctx, prices)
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

	items, _, err := s.contractFragmentation.GetContractFragmentations(ctx, request)
	if err != nil {
		return nil, "", fmt.Errorf("get contract fragmentations: %w", err)
	}

	reader, err := excel.GenerateContractFragmentationExcelStream(ctx, items)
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
	// Export all pre-winner suspicious contracts (no pagination limit for export).
	filter := suspicious_contracts.ListFilter{
		Page:     1,
		PageSize: unloadMaxExportRows,
	}

	items, _, _, _, err := s.suspiciousContracts.ListContracts(ctx, filter)
	if err != nil {
		return nil, "", fmt.Errorf("get suspicious contracts: %w", err)
	}

	reader, err := excel.GenerateSuspiciousContractsExcelStream(ctx, items)
	if err != nil {
		return nil, "", fmt.Errorf("generate Excel for suspicious contracts: %w", err)
	}

	fileName, err := generateFileName(unload.Indicator.GetIndicatorName(), unload.ID, s.secretKey)
	if err != nil {
		return nil, "", fmt.Errorf("generate filename: %w", err)
	}
	return reader, fileName, nil
}
