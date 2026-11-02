package excel

import (
	"compress/flate"
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
)

type sourceSpool struct {
	files       []*os.File
	reservation *spoolReservation
	writer      *quotaWriter
	directory   string
}

func (s *sourceSpool) close() error {
	var result error
	for _, file := range s.files {
		result = errors.Join(result, file.Close(), os.Remove(file.Name()))
	}
	return result
}

func prepareAllIndicatorsSources(
	ctx context.Context,
	sources AllIndicatorsSources,
) (AllIndicatorsSources, func() error, error) {
	if sources.Open == nil {
		return sources, func() error { return nil }, nil
	}

	if sources.SpoolBudget == nil {
		return AllIndicatorsSources{}, nil, errors.New("all-indicators spool budget is not configured")
	}
	spoolCtx, release, err := sources.SpoolBudget.Begin(ctx)
	if err != nil {
		return AllIndicatorsSources{}, nil, fmt.Errorf("admit all-indicators spool: %w", err)
	}
	session, ok := spoolSessionFromContext(spoolCtx)
	if !ok {
		_ = release()
		return AllIndicatorsSources{}, nil, errors.New("all-indicators spool session is unavailable")
	}
	spool := &sourceSpool{
		reservation: session.reservation,
		directory:   session.reservation.directory,
		writer:      session.writer,
	}
	opened, closeSnapshot, err := sources.Open(spoolCtx)
	if err != nil {
		return AllIndicatorsSources{}, nil, errors.Join(err, spool.close(), release())
	}
	spooled, spoolErr := spoolAllIndicatorsSources(spoolCtx, opened, spool)
	closeErr := closeSnapshot()
	if spoolErr != nil || closeErr != nil {
		cleanupErr := spool.close()
		return AllIndicatorsSources{}, nil, errors.Join(spoolErr, closeErr, cleanupErr, release())
	}
	spooled.spoolContext = spoolCtx
	return spooled, func() error { return errors.Join(spool.close(), release()) }, nil
}

func spoolAllIndicatorsSources(
	ctx context.Context,
	sources AllIndicatorsSources,
	spool *sourceSpool,
) (AllIndicatorsSources, error) {
	contractDiffs, err := spoolIndicatorSource(ctx, "contract-diffs", sources.ContractDiffs, spool)
	if err != nil {
		return AllIndicatorsSources{}, err
	}
	pairs, err := spoolIndicatorSource(ctx, "partnerships", sources.CustomerSupplierPairs, spool)
	if err != nil {
		return AllIndicatorsSources{}, err
	}
	problematic, err := spoolIndicatorSource(ctx, "problematic-contracts", sources.ProblematicContracts, spool)
	if err != nil {
		return AllIndicatorsSources{}, err
	}
	dumping, err := spoolIndicatorSource(ctx, "dumping-contracts", sources.DumpingContracts, spool)
	if err != nil {
		return AllIndicatorsSources{}, err
	}
	minimalDumping, err := spoolIndicatorSource(ctx, "minimal-dumping-contracts", sources.MinimalDumpingContracts, spool)
	if err != nil {
		return AllIndicatorsSources{}, err
	}
	contracts, err := spoolIndicatorSource(ctx, "contracts", sources.Contracts, spool)
	if err != nil {
		return AllIndicatorsSources{}, err
	}
	payments, err := spoolIndicatorSource(ctx, "payments", sources.ContractPayments, spool)
	if err != nil {
		return AllIndicatorsSources{}, err
	}
	return AllIndicatorsSources{
		ContractDiffs:           contractDiffs,
		CustomerSupplierPairs:   pairs,
		ProblematicContracts:    problematic,
		DumpingContracts:        dumping,
		MinimalDumpingContracts: minimalDumping,
		Contracts:               contracts,
		ContractPayments:        payments,
	}, nil
}

func spoolIndicatorSource[T any](
	ctx context.Context,
	name string,
	source func(context.Context, func([]T) error) error,
	spool *sourceSpool,
) (func(context.Context, func([]T) error) error, error) {
	if source == nil {
		return nil, fmt.Errorf("source %s is nil", name)
	}
	file, createErr := os.CreateTemp(
		spool.directory,
		"source-"+name+"-*",
	)
	if createErr != nil {
		return nil, fmt.Errorf("create %s spool: %w", name, createErr)
	}
	spool.files = append(spool.files, file)
	spool.writer.writer = file
	// Contract rows repeat addresses and names, so the fastest level already
	// keeps a country-wide export a fraction of its plain size on disk.
	compressor, compressErr := flate.NewWriter(spool.writer, flate.BestSpeed)
	if compressErr != nil {
		return nil, fmt.Errorf("compress %s spool: %w", name, compressErr)
	}
	encoder := gob.NewEncoder(compressor)
	sourceErr := source(ctx, func(batch []T) error {
		if contextErr := ctx.Err(); contextErr != nil {
			return contextErr
		}
		if encodeErr := encoder.Encode(batch); encodeErr != nil {
			return fmt.Errorf("encode %s batch: %w", name, encodeErr)
		}
		return nil
	})
	if sourceErr != nil {
		return nil, fmt.Errorf("spool %s: %w", name, sourceErr)
	}
	if closeErr := compressor.Close(); closeErr != nil {
		return nil, fmt.Errorf("finish %s spool: %w", name, closeErr)
	}

	return func(ctx context.Context, yield func([]T) error) error {
		if _, seekErr := file.Seek(0, io.SeekStart); seekErr != nil {
			return fmt.Errorf("rewind %s spool: %w", name, seekErr)
		}
		decompressor := flate.NewReader(file)
		defer decompressor.Close()
		decoder := gob.NewDecoder(decompressor)
		for {
			if contextErr := ctx.Err(); contextErr != nil {
				return contextErr
			}
			var batch []T
			decodeErr := decoder.Decode(&batch)
			if errors.Is(decodeErr, io.EOF) {
				return nil
			}
			if decodeErr != nil {
				return fmt.Errorf("decode %s batch: %w", name, decodeErr)
			}
			if yieldErr := yield(batch); yieldErr != nil {
				return yieldErr
			}
		}
	}, nil
}
