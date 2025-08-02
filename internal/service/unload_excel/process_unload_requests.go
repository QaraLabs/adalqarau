package unload_excel

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/model/export"

	"github.com/DACA-Project/daca-api/internal/adapter/excel"
	"github.com/DACA-Project/daca-api/tools/logger"
)

func (s *Service) ProcessUnloadRequests(ctx context.Context) error {
	for {
		unload, err := s.repo.GetNextUnloadRequest(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				logger.Info(ctx, "No more unload requests to process")
				return nil
			}
			logger.Error(ctx, "Failed to fetch unload request", logger.WithError(err))
			return err
		}

		reader, fileName, err := s.generateExcelFile(ctx, unload)
		if err != nil {
			logger.Error(ctx, "Excel file generation failed", logger.WithError(err))
			_ = s.repo.UpdateUnloadStatus(ctx, unload.ID, export.UnloadStatusFailed)

			// Send notification about failed unload
			unload.Status = export.UnloadStatusFailed
			if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
				logger.Error(
					ctx,
					"Failed to send personal telegram notification for unload failure",
					logger.WithError(notifyErr),
				)
			}
			continue
		}

		if err = s.uploadAndCompleteUnload(ctx, unload, reader, fileName); err != nil {
			logger.Error(ctx, "Failed to complete unload process", logger.WithError(err))
			_ = s.repo.UpdateUnloadStatus(ctx, unload.ID, export.UnloadStatusFailed)

			// Send notification about failed unload
			unload.Status = export.UnloadStatusFailed
			if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
				logger.Error(
					ctx,
					"Failed to send personal telegram notification for unload failure",
					logger.WithError(notifyErr),
				)
			}
			continue
		}

		logger.Infof(ctx, "Successfully processed unload request ID: %d", unload.ID)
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
		return fmt.Errorf("failed to read Excel stream: %w", err)
	}

	key, err := s.s3.UploadFile(
		ctx,
		"dacadb",
		fileName,
		buf.Bytes(),
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	if err != nil {
		return fmt.Errorf("failed to upload file to S3: %w", err)
	}

	url, err := s.s3.GetPermanentFileURL("dacadb", key)
	if err != nil {
		return fmt.Errorf("failed to get permanent file URL: %w", err)
	}

	if err = s.repo.CompleteUnload(ctx, unload.ID, url); err != nil {
		return fmt.Errorf("failed to update unload status: %w", err)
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

func (s *Service) handleContractDiff(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	contractDiffRequest := unload.Request
	contractDiffRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	contractDiffs, _, err := s.contractDiff.GetContractDiffs(ctx, contractDiffRequest)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get contract diffs: %w", err)
	}

	reader, err := excel.GenerateContractDiffExcelStream(ctx, contractDiffs)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate Excel for contract diffs: %w", err)
	}

	fileName := fmt.Sprintf("contract_diff_%d.xlsx", unload.ID)
	return reader, fileName, nil
}

func (s *Service) handleCustomerSupplierPairs(
	ctx context.Context,
	unload export.Unload,
) (*io.PipeReader, string, error) {
	customerSupplierPairRequest := unload.Request
	customerSupplierPairRequest.SortCriteria = []string{} // Clear sort criteria to avoid table alias conflicts

	pairs, _, err := s.customerSupplierPair.GetCustomerSupplierPairs(
		ctx,
		customerSupplierPairRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get customer supplier pairs: %w", err)
	}

	reader, err := excel.GenerateCustomerSupplierPairsExcelStream(ctx, pairs)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate Excel for pairs: %w", err)
	}

	fileName := fmt.Sprintf("customer_supplier_pairs_%d.xlsx", unload.ID)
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
		return nil, "", fmt.Errorf("failed to get problematic contracts: %w", err)
	}

	reader, err := excel.GenerateProblematicContractsExcelStream(ctx, problematicContracts)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate Excel for problematic contracts: %w", err)
	}

	fileName := fmt.Sprintf("problematic_contracts_%d.xlsx", unload.ID)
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
		return nil, "", fmt.Errorf("failed to get contract diffs: %w", err)
	}

	pairs, _, err := s.customerSupplierPair.GetCustomerSupplierPairs(
		ctx,
		customerSupplierPairRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get customer supplier pairs: %w", err)
	}

	problematicContracts, _, err := s.problematicContracts.GetProblematicContracts(
		ctx,
		problematicContractsRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get problematic contracts: %w", err)
	}

	dumpingContracts, _, err := s.dumpingContracts.GetDumpingContracts(ctx, dumpingContractsRequest)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get dumping contracts: %w", err)
	}

	minimalDumpingContracts, _, err := s.minimalDumpingContracts.GetMinimalDumpingContracts(
		ctx,
		minimalDumpingContractsRequest,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get minimal dumping contracts: %w", err)
	}

	contracts, _, err := s.contract.GetContracts(ctx, baseRequest)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get contracts: %w", err)
	}

	contractPayments, _, err := s.contract.GetContractPayments(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get contract payments: %w", err)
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
		return nil, "", fmt.Errorf("failed to generate Excel for all indicators: %w", err)
	}

	fileName := fmt.Sprintf("all_indicators_%d.xlsx", unload.ID)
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
		return nil, "", fmt.Errorf("failed to get dumping contracts: %w", err)
	}

	reader, err := excel.GenerateDumpingContractsExcelStream(ctx, dumpingContracts)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate Excel for dumping contracts: %w", err)
	}

	fileName := fmt.Sprintf("dumping_contracts_%d.xlsx", unload.ID)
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
		return nil, "", fmt.Errorf("failed to get minimal dumping contracts: %w", err)
	}

	reader, err := excel.GenerateMinimalDumpingContractsExcelStream(ctx, minimalDumpingContracts)
	if err != nil {
		return nil, "", fmt.Errorf(
			"failed to generate Excel for minimal dumping contracts: %w",
			err,
		)
	}

	fileName := fmt.Sprintf("minimal_dumping_contracts_%d.xlsx", unload.ID)
	return reader, fileName, nil
}
