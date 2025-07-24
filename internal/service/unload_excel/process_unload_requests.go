package unload_excel

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"

	"github.com/DACA-Project/daca-api/internal/adapter/excel"
	"github.com/DACA-Project/daca-api/internal/models"
	"github.com/rs/zerolog/log"
)

func (s *Service) ProcessUnloadRequests(ctx context.Context) error {
	for {
		unload, err := s.repo.GetNextUnloadRequest(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				log.Info().Msg("No more unload requests to process")
				return nil
			}
			log.Error().Err(err).Msg("Failed to fetch unload request")
			return err
		}

		reader, fileName, err := s.generateExcelFile(ctx, unload)
		if err != nil {
			log.Error().Err(err).Msg("Excel file generation failed")
			_ = s.repo.UpdateUnloadStatus(ctx, unload.ID, models.UnloadStatusFailed)

			// Send notification about failed unload
			unload.Status = models.UnloadStatusFailed
			if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
				log.Error().
					Err(notifyErr).
					Msg("Failed to send personal telegram notification for unload failure")
			}
			continue
		}

		if err = s.uploadAndCompleteUnload(ctx, unload, reader, fileName); err != nil {
			log.Error().Err(err).Msg("Failed to complete unload process")
			_ = s.repo.UpdateUnloadStatus(ctx, unload.ID, models.UnloadStatusFailed)

			// Send notification about failed unload
			unload.Status = models.UnloadStatusFailed
			if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
				log.Error().
					Err(notifyErr).
					Msg("Failed to send personal telegram notification for unload failure")
			}
			continue
		}

		log.Info().Msgf("Successfully processed unload request ID: %d", unload.ID)
	}
}

func (s *Service) generateExcelFile(
	ctx context.Context,
	unload models.Unload,
) (*io.PipeReader, string, error) {
	var (
		reader   *io.PipeReader
		fileName string
		err      error
	)

	switch unload.Indicator {
	case models.IndicatorContractDiff:
		reader, fileName, err = s.handleContractDiff(ctx, unload)
	case models.IndicatorCustomerSupplierPairs:
		reader, fileName, err = s.handleCustomerSupplierPairs(ctx, unload)
	case models.IndicatorProblematicContracts:
		reader, fileName, err = s.handleProblematicContracts(ctx, unload)
	case models.IndicatorAllIndicators:
		reader, fileName, err = s.handlerAllIndicators(ctx, unload)
	case models.IndicatorDumpingContracts:
		reader, fileName, err = s.handleDumpingContracts(ctx, unload)
	case models.IndicatorMinimalDumpingContracts:
		reader, fileName, err = s.handleMinimalDumpingContracts(ctx, unload)
	case models.IndicatorUnknown:
		return nil, "", fmt.Errorf("unknown indicator: %v", unload.Indicator)
	default:
		return nil, "", fmt.Errorf("unknown indicator: %v", unload.Indicator)
	}

	return reader, fileName, err
}

func (s *Service) uploadAndCompleteUnload(
	ctx context.Context,
	unload models.Unload,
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

	unload.Status = models.UnloadStatusCompleted
	unload.URL = url

	// Send notification to general channel
	if notifyErr := s.telegram.NotifyUnloadCompleted(ctx, unload); notifyErr != nil {
		log.Error().Err(notifyErr).Msg("Failed to send telegram notification for unload completion")
	}

	// Send personal notification to user
	if notifyErr := s.telegram.NotifyUserUnloadCompleted(ctx, unload); notifyErr != nil {
		log.Error().
			Err(notifyErr).
			Msg("Failed to send personal telegram notification for unload completion")
	}

	return nil
}

func (s *Service) handleContractDiff(
	ctx context.Context,
	unload models.Unload,
) (*io.PipeReader, string, error) {
	contractDiffs, _, err := s.contractDiff.GetContractDiffs(ctx, unload.Request)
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
	unload models.Unload,
) (*io.PipeReader, string, error) {
	pairs, _, err := s.customerSupplierPair.GetCustomerSupplierPairs(ctx, unload.Request)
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
	unload models.Unload,
) (*io.PipeReader, string, error) {
	problematicContracts, _, err := s.problematicContracts.GetProblematicContracts(
		ctx,
		unload.Request,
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
	unload models.Unload,
) (*io.PipeReader, string, error) {
	unload.Request.Hidden = true
	contractDiffs, _, err := s.contractDiff.GetContractDiffs(ctx, unload.Request)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get contract diffs: %w", err)
	}

	pairs, _, err := s.customerSupplierPair.GetCustomerSupplierPairs(ctx, unload.Request)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get customer supplier pairs: %w", err)
	}

	problematicContracts, _, err := s.problematicContracts.GetProblematicContracts(
		ctx,
		unload.Request,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get problematic contracts: %w", err)
	}

	dumpingContracts, _, err := s.dumpingContracts.GetDumpingContracts(ctx, unload.Request)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get dumping contracts: %w", err)
	}

	minimalDumpingContracts, _, err := s.minimalDumpingContracts.GetMinimalDumpingContracts(
		ctx,
		unload.Request,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get minimal dumping contracts: %w", err)
	}

	contracts, _, err := s.contract.GetContracts(ctx, unload.Request)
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
	unload models.Unload,
) (*io.PipeReader, string, error) {
	dumpingContracts, _, err := s.dumpingContracts.GetDumpingContracts(ctx, unload.Request)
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
	unload models.Unload,
) (*io.PipeReader, string, error) {
	minimalDumpingContracts, _, err := s.minimalDumpingContracts.GetMinimalDumpingContracts(
		ctx,
		unload.Request,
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
