package unloadexcel

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	modelcontract "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

const (
	unloadMaxExportRows                = 1000000
	allIndicatorsExportBatchSize int32 = 4000
)

var errExportRowLimitReached = errors.New("export row limit reached")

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
	sources := AllIndicatorsSources{
		Open: func(ctx context.Context) (AllIndicatorsSources, func() error, error) {
			return s.openAllIndicatorsSources(ctx, requests)
		},
	}

	reader, err := s.workbookRenderer.AllIndicators(ctx, sources)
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
) (AllIndicatorsSources, func() error, error) {
	if s.openAllIndicatorsSnapshot == nil {
		return AllIndicatorsSources{}, nil, errors.New("all-indicators snapshot is not configured")
	}
	snapshot, err := s.openAllIndicatorsSnapshot(ctx, s.allIndicatorsDeadline)
	if err != nil {
		return AllIndicatorsSources{}, nil, err
	}
	return allIndicatorsSources(snapshot, requests), snapshot.Close, nil
}

func allIndicatorsSources(snapshot AllIndicatorsSnapshot, requests allIndicatorsRequests) AllIndicatorsSources {
	return AllIndicatorsSources{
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
