package unloadexcel

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	serviceanomalousprices "github.com/QaraLabs/adalqarau/src/backend/internal/service/anomalous_prices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const (
	exportRecordLimit = 1000000 // Maximum records to export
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

	processed := 0
	for {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return processed, fmt.Errorf("%s: %w", op, ctx.Err())
		default:
		}

		unload, err := s.repo.ClaimNextUnloadRequest(ctx)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				logger.Info(ctx, "No more unload requests to process", slog.String("operation", op))
				return processed, nil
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
}

func (s *Service) ProcessSingleUnloadRequest(ctx context.Context, unload export.Unload) error {
	const op = "unload_excel.Service.ProcessSingleUnloadRequest"

	reader, fileName, err := s.generateExcelFile(ctx, unload)
	if err != nil {
		s.markUnloadFailed(ctx, unload)
		return fmt.Errorf("%s: generate Excel file for unload %d: %w", op, unload.ID, err)
	}

	if err = s.uploadAndCompleteUnload(ctx, unload, reader, fileName); err != nil {
		s.markUnloadFailed(ctx, unload)
		return fmt.Errorf("%s: complete unload %d: %w", op, unload.ID, err)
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

	unload, err := s.repo.GetUnloadRequestByID(ctx, unloadID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err = s.ProcessSingleUnloadRequest(ctx, unload); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *Service) markUnloadFailed(ctx context.Context, unload export.Unload) {
	_ = s.repo.UpdateUnloadStatus(ctx, unload.ID, export.UnloadStatusFailed)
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
	buf := new(bytes.Buffer)
	if _, err := io.Copy(buf, reader); err != nil {
		return fmt.Errorf("read Excel stream: %w", err)
	}

	bucket := s.s3.GetBucket()
	key, err := s.s3.UploadFile(
		ctx,
		bucket,
		fileName,
		buf.Bytes(),
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	if err != nil {
		return fmt.Errorf("upload file to S3: %w", err)
	}

	url, err := s.s3.GetPermanentFileURL(bucket, key)
	if err != nil {
		return fmt.Errorf("get permanent file URL: %w", err)
	}

	if err = s.repo.CompleteUnload(ctx, unload.ID, url); err != nil {
		return fmt.Errorf("complete unload status: %w", err)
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

	var reader *io.PipeReader
	var err error

	// If Year=0 (all-time export), create 2 sheets: all-time and yearly
	if baseRequest.Year == 0 {
		// Fetch all-time data (year=0 in DB)
		allTimeRequest := baseRequest
		allTimeRequest.YearFilterMode = export.YearFilterModeAllTimeOnly
		allTimePairs, _, allTimeErr := s.customerSupplierPair.GetCustomerSupplierPairs(
			ctx,
			allTimeRequest,
		)
		if allTimeErr != nil {
			return nil, "", fmt.Errorf("get all-time pairs: %w", allTimeErr)
		}

		// Fetch yearly data (year>0 in DB)
		yearlyRequest := baseRequest
		yearlyRequest.YearFilterMode = export.YearFilterModeYearlyOnly
		yearlyPairs, _, yearlyErr := s.customerSupplierPair.GetCustomerSupplierPairs(
			ctx,
			yearlyRequest,
		)
		if yearlyErr != nil {
			return nil, "", fmt.Errorf("get yearly pairs: %w", yearlyErr)
		}

		reader, err = excel.GenerateCustomerSupplierPairsMultiSheetExcelStream(
			ctx,
			allTimePairs,
			yearlyPairs,
		)
		if err != nil {
			return nil, "", fmt.Errorf("generate multi-sheet Excel for pairs: %w", err)
		}
	} else {
		// Single year export - use original behavior
		pairs, _, pairsErr := s.customerSupplierPair.GetCustomerSupplierPairs(ctx, baseRequest)
		if pairsErr != nil {
			return nil, "", fmt.Errorf("get customer supplier pairs: %w", pairsErr)
		}

		reader, err = excel.GenerateCustomerSupplierPairsExcelStream(ctx, pairs)
		if err != nil {
			return nil, "", fmt.Errorf("generate Excel for pairs: %w", err)
		}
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

func (s *Service) handlerAllIndicators(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	baseRequest := unload.Request
	baseRequest.Hidden = true

	// Create service-specific requests with cleared sort criteria to avoid table alias conflicts
	contractDiffRequest := baseRequest
	contractDiffRequest.SortCriteria = []string{} // Clear sort criteria to use defaults

	customerSupplierPairRequest := baseRequest
	customerSupplierPairRequest.SortCriteria = []string{} // Clear sort criteria to use defaults

	problematicContractsRequest := baseRequest
	problematicContractsRequest.SortCriteria = []string{} // Clear sort criteria to use defaults

	dumpingContractsRequest := baseRequest
	dumpingContractsRequest.SortCriteria = []string{} // Clear sort criteria to use defaults

	minimalDumpingContractsRequest := baseRequest
	minimalDumpingContractsRequest.SortCriteria = []string{} // Clear sort criteria to use defaults

	contractDiffs, _, err := s.contractDiff.GetContractDiffs(ctx, contractDiffRequest)
	if err != nil {
		return nil, "", fmt.Errorf("get contract diffs: %w", err)
	}

	pairs, _, err := s.customerSupplierPair.GetCustomerSupplierPairs(
		ctx,
		customerSupplierPairRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("get customer supplier pairs: %w", err)
	}

	problematicContracts, _, err := s.problematicContracts.GetProblematicContracts(
		ctx,
		problematicContractsRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("get problematic contracts: %w", err)
	}

	dumpingContracts, _, err := s.dumpingContracts.GetDumpingContracts(ctx, dumpingContractsRequest)
	if err != nil {
		return nil, "", fmt.Errorf("get dumping contracts: %w", err)
	}

	minimalDumpingContracts, _, err := s.minimalDumpingContracts.GetMinimalDumpingContracts(
		ctx,
		minimalDumpingContractsRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("get minimal dumping contracts: %w", err)
	}

	contracts, _, err := s.contract.GetContracts(ctx, baseRequest)
	if err != nil {
		return nil, "", fmt.Errorf("get contracts: %w", err)
	}

	contractPayments, _, err := s.contract.GetContractPayments(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("get contract payments: %w", err)
	}

	reader, err := excel.GenerateAllIndicatorsExcelStream(
		ctx,
		contractDiffs,
		pairs,
		problematicContracts,
		dumpingContracts,
		minimalDumpingContracts,
		contracts,
		contractPayments,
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

	var reader *io.PipeReader
	var err error

	// If Year=0 (all-time export), create 4 sheets: pairs/triples all-time and yearly
	if baseRequest.Year == 0 {
		// Fetch pairs all-time (participantCount=2, year=0)
		pairsAllTimeRequest := baseRequest
		pairsAllTimeRequest.ParticipantCount = 2
		pairsAllTimeRequest.YearFilterMode = export.YearFilterModeAllTimeOnly
		pairsAllTime, _, pairsAllTimeErr := s.frequentCobidders.GetFrequentCobidders(
			ctx,
			pairsAllTimeRequest,
		)
		if pairsAllTimeErr != nil {
			return nil, "", fmt.Errorf("get pairs all-time: %w", pairsAllTimeErr)
		}

		// Fetch triples all-time (participantCount=3, year=0)
		triplesAllTimeRequest := baseRequest
		triplesAllTimeRequest.ParticipantCount = 3
		triplesAllTimeRequest.YearFilterMode = export.YearFilterModeAllTimeOnly
		triplesAllTime, _, triplesAllTimeErr := s.frequentCobidders.GetFrequentCobidders(
			ctx,
			triplesAllTimeRequest,
		)
		if triplesAllTimeErr != nil {
			return nil, "", fmt.Errorf("get triples all-time: %w", triplesAllTimeErr)
		}

		// Fetch pairs yearly (participantCount=2, year>0)
		pairsYearlyRequest := baseRequest
		pairsYearlyRequest.ParticipantCount = 2
		pairsYearlyRequest.YearFilterMode = export.YearFilterModeYearlyOnly
		pairsYearly, _, pairsYearlyErr := s.frequentCobidders.GetFrequentCobidders(
			ctx,
			pairsYearlyRequest,
		)
		if pairsYearlyErr != nil {
			return nil, "", fmt.Errorf("get pairs yearly: %w", pairsYearlyErr)
		}

		// Fetch triples yearly (participantCount=3, year>0)
		triplesYearlyRequest := baseRequest
		triplesYearlyRequest.ParticipantCount = 3
		triplesYearlyRequest.YearFilterMode = export.YearFilterModeYearlyOnly
		triplesYearly, _, triplesYearlyErr := s.frequentCobidders.GetFrequentCobidders(
			ctx,
			triplesYearlyRequest,
		)
		if triplesYearlyErr != nil {
			return nil, "", fmt.Errorf("get triples yearly: %w", triplesYearlyErr)
		}

		data := excel.FrequentCobiddersMultiSheetData{
			PairsAllTime:   pairsAllTime,
			TriplesAllTime: triplesAllTime,
			PairsYearly:    pairsYearly,
			TriplesYearly:  triplesYearly,
		}

		reader, err = excel.GenerateFrequentCobiddersMultiSheetExcelStream(ctx, data)
		if err != nil {
			return nil, "", fmt.Errorf(
				"generate multi-sheet Excel for cobidders: %w",
				err,
			)
		}
	} else {
		// Single year export - use original behavior
		cobidders, _, cobiddersErr := s.frequentCobidders.GetFrequentCobidders(ctx, baseRequest)
		if cobiddersErr != nil {
			return nil, "", fmt.Errorf("get frequent cobidders: %w", cobiddersErr)
		}

		// Default to 2 participants if not specified
		participantCount := baseRequest.ParticipantCount
		if participantCount == 0 {
			participantCount = 2
		}
		reader, err = excel.GenerateFrequentCobiddersExcelStream(ctx, cobidders, participantCount)
		if err != nil {
			return nil, "", fmt.Errorf("generate Excel for frequent cobidders: %w", err)
		}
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
		Limit: exportRecordLimit,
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
		PageSize: exportRecordLimit,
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
