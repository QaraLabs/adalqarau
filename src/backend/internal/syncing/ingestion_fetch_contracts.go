package syncing

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/retry"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	syncmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
)

const (
	goszakupFetchRetries   = 6
	goszakupFetchDelay     = 2 * time.Second
	goszakupFetchMaxDelay  = 30 * time.Second
	archivalFetchBatchSize = 200
)

type ProcurementFilter struct {
	IDs            []int64
	Limit          int
	After          int64
	LastUpdateDate []string
	FinYear        int
}

type SyncPageResult = syncmodel.SyncPageResult

const (
	// contractEntityType is the entity type for contracts in cron_info table.
	contractEntityType = "contract"

	// syncBufferDays is the number of days to look back when syncing.
	// This ensures we catch contracts that might have been updated after the last sync.
	syncBufferDays = 3
)

func (s *IngestionService) FetchContracts(ctx context.Context) error {
	const op = "contract.Service.FetchContracts"

	s.logger.InfoContext(ctx, "Fetching contracts by lastUpdateDate...")

	// Get last sync time
	lastSyncTime, err := s.GetLastSyncTime(ctx, contractEntityType)
	if err != nil {
		return fmt.Errorf("get last sync time: %w", err)
	}

	// Apply buffer to catch any missed updates
	syncFrom := lastSyncTime.AddDate(0, 0, -syncBufferDays)
	syncTo := time.Now()

	s.logger.InfoContext(ctx, "Sync date range",
		slog.String("operation", op),
		slog.String("from", syncFrom.Format("2006-01-02")),
		slog.String("to", syncTo.Format("2006-01-02")))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	// Create date filter for API
	dateFilter := []string{
		syncFrom.Format("2006-01-02"),
		syncTo.Format("2006-01-02"),
	}

	if err = s.fetchContractsByDateLoop(ctx, dateFilter, progress); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// Update last sync time on success
	if err = s.UpdateLastSyncTime(ctx, contractEntityType, syncTo); err != nil {
		return fmt.Errorf("update last sync time: %w", err)
	}

	s.logger.InfoContext(ctx, "Sync completed successfully",
		slog.String("operation", op),
		slog.Int("total_synced", progress.total()))

	return nil
}

func (s *IngestionService) fetchContractsByDateLoop(
	ctx context.Context,
	dateFilter []string,
	progress *progressTracker,
) error {
	var after int64
	seenCursors := map[int64]struct{}{after: {}}

	for {
		if err := ctx.Err(); err != nil {
			s.logger.InfoContext(ctx, "Cron job canceled")
			return err
		}

		contracts, err := s.fetchBatchByDate(ctx, dateFilter, after)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}

		if len(contracts) == 0 {
			s.logger.InfoContext(ctx, "No more contracts to fetch",
				slog.Int("total_synced", progress.total()))
			return nil
		}

		if err = s.SaveContracts(ctx, contracts); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return fmt.Errorf("save contracts: %w", err)
		}
		if err = ctx.Err(); err != nil {
			return err
		}

		count := len(contracts)
		progress.add(count)

		// Move cursor forward for pagination
		nextAfter := contracts[count-1].ID
		if nextAfter == after {
			return fmt.Errorf(
				"pagination cursor did not advance: previous_after=%d, next_after=%d",
				after,
				nextAfter,
			)
		}
		if _, exists := seenCursors[nextAfter]; exists {
			return fmt.Errorf("pagination cursor loop detected: next_after=%d", nextAfter)
		}

		after = nextAfter
		seenCursors[after] = struct{}{}
	}
}

func (s *IngestionService) fetchBatchByDate(
	ctx context.Context,
	dateFilter []string,
	after int64,
) ([]contract.Contract, error) {
	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("read business config: %w", err)
	}

	filter := ProcurementFilter{
		Limit:          businessCfg.FetchContractsBatchSize,
		After:          after,
		LastUpdateDate: dateFilter,
	}

	retrier := retry.New(retry.Config{
		MaxRetries:    goszakupFetchRetries,
		BaseDelay:     goszakupFetchDelay,
		MaxDelay:      goszakupFetchMaxDelay,
		RetryIf:       IsProcurementRetryable,
		DelayForError: ProcurementRetryAfter,
		OnRetry: func(n uint, retryErr error) {
			s.logger.WarnContext(
				ctx,
				"Retrying Goszakup contract batch fetch",
				slog.Uint64("attempt", uint64(n+1)),
				slog.Int64("after", after),
				logging.WithError(retryErr),
			)
		},
	})

	contracts, err := retry.DoWithResult(ctx, retrier, func(runCtx context.Context) ([]contract.Contract, error) {
		if s.procurementClient == nil {
			return nil, fmt.Errorf("procurement client is not configured")
		}
		return s.procurementClient.FetchContracts(runCtx, filter)
	})
	if err != nil {
		return nil, fmt.Errorf("query contracts: %w", err)
	}

	return contracts, nil
}

func (s *IngestionService) fetchBatchByFinYear(
	ctx context.Context,
	finYear int,
	after int64,
) ([]contract.Contract, error) {
	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("read business config: %w", err)
	}

	filter := ProcurementFilter{
		Limit:   max(businessCfg.FetchContractsBatchSize, archivalFetchBatchSize),
		After:   after,
		FinYear: finYear,
	}

	retrier := retry.New(retry.Config{
		MaxRetries:    goszakupFetchRetries,
		BaseDelay:     goszakupFetchDelay,
		MaxDelay:      goszakupFetchMaxDelay,
		RetryIf:       IsProcurementRetryable,
		DelayForError: ProcurementRetryAfter,
		OnRetry: func(n uint, retryErr error) {
			s.logger.WarnContext(
				ctx,
				"Retrying Goszakup contract fin year fetch",
				slog.Uint64("attempt", uint64(n+1)),
				slog.Int("fin_year", finYear),
				slog.Int64("after", after),
				logging.WithError(retryErr),
			)
		},
	})

	contracts, err := retry.DoWithResult(ctx, retrier, func(runCtx context.Context) ([]contract.Contract, error) {
		if s.procurementClient == nil {
			return nil, fmt.Errorf("procurement client is not configured")
		}
		return s.procurementClient.FetchContracts(runCtx, filter)
	})
	if err != nil {
		return nil, fmt.Errorf("query contracts: %w", err)
	}

	return contracts, nil
}

// FetchContractsForDateRange syncs contracts for a specific date range.
// It fetches all contracts updated between syncFrom and syncTo dates.
func (s *IngestionService) FetchContractsForDateRange(
	ctx context.Context,
	syncFrom time.Time,
	syncTo time.Time,
) error {
	const op = "contract.Service.FetchContractsForDateRange"

	s.logger.InfoContext(ctx, "Fetching contracts for date range",
		slog.String("operation", op),
		slog.String("from", syncFrom.Format("2006-01-02")),
		slog.String("to", syncTo.Format("2006-01-02")))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	dateFilter := []string{
		syncFrom.Format("2006-01-02"),
		syncTo.Format("2006-01-02"),
	}

	if err := s.fetchContractsByDateLoop(ctx, dateFilter, progress); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.logger.InfoContext(ctx, "Date range sync completed",
		slog.String("operation", op),
		slog.Int("total_synced", progress.total()))

	return nil
}

func (s *IngestionService) FetchContractsForFinYear(
	ctx context.Context,
	finYear int,
) error {
	const op = "contract.Service.FetchContractsForFinYear"

	s.logger.InfoContext(ctx, "Fetching contracts for fin year",
		slog.String("operation", op),
		slog.Int("fin_year", finYear))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	if err := s.fetchContractsByFinYearLoop(ctx, finYear, progress); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.logger.InfoContext(ctx, "Fin year sync completed",
		slog.String("operation", op),
		slog.Int("fin_year", finYear),
		slog.Int("total_synced", progress.total()))

	return nil
}

func (s *IngestionService) FetchArchivalContractsForFinYear(
	ctx context.Context,
	finYear int,
) error {
	const op = "contract.Service.FetchArchivalContractsForFinYear"

	s.logger.InfoContext(ctx, "Fetching archival contracts for fin year",
		slog.String("operation", op),
		slog.Int("fin_year", finYear))

	progress := s.initProgressTracker(ctx)
	defer close(progress.done)

	if err := s.fetchArchivalContractsByFinYearLoop(ctx, finYear, progress); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	s.logger.InfoContext(ctx, "Archival fin year sync completed",
		slog.String("operation", op),
		slog.Int("fin_year", finYear),
		slog.Int("total_synced", progress.total()))

	return nil
}

func (s *IngestionService) fetchArchivalContractsByFinYearLoop(
	ctx context.Context,
	finYear int,
	progress *progressTracker,
) error {
	var after int64
	seenCursors := map[int64]struct{}{after: {}}

	for {
		if err := ctx.Err(); err != nil {
			s.logger.InfoContext(ctx, "Archival fin year sync canceled", slog.Int("fin_year", finYear))
			return err
		}

		contracts, err := s.fetchArchivalBatchByFinYear(ctx, finYear, after)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if len(contracts) == 0 {
			s.logger.InfoContext(ctx, "No more archival contracts to fetch",
				slog.Int("fin_year", finYear),
				slog.Int64("after", after),
				slog.Int("total_synced", progress.total()))
			return nil
		}

		if err = s.SaveContracts(ctx, contracts); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return fmt.Errorf("save archival contracts batch: %w", err)
		}
		if err = ctx.Err(); err != nil {
			return err
		}

		count := len(contracts)
		progress.add(count)

		nextAfter := contracts[count-1].ID
		if nextAfter == after {
			return fmt.Errorf(
				"archival pagination cursor did not advance: previous_after=%d, next_after=%d",
				after,
				nextAfter,
			)
		}
		if _, exists := seenCursors[nextAfter]; exists {
			return fmt.Errorf("archival pagination cursor loop detected: next_after=%d", nextAfter)
		}

		after = nextAfter
		seenCursors[after] = struct{}{}
	}
}

func (s *IngestionService) fetchArchivalBatchByFinYear(
	ctx context.Context,
	finYear int,
	after int64,
) ([]contract.Contract, error) {
	businessCfg, err := s.configRepo.GetBusinessConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("read business config: %w", err)
	}

	filter := ProcurementFilter{
		Limit:   businessCfg.FetchContractsBatchSize,
		After:   after,
		FinYear: finYear,
	}

	retrier := retry.New(retry.Config{
		MaxRetries:    goszakupFetchRetries,
		BaseDelay:     goszakupFetchDelay,
		MaxDelay:      goszakupFetchMaxDelay,
		RetryIf:       IsProcurementRetryable,
		DelayForError: ProcurementRetryAfter,
		OnRetry: func(n uint, retryErr error) {
			s.logger.WarnContext(
				ctx,
				"Retrying Goszakup archival contract fin year fetch",
				slog.Uint64("attempt", uint64(n+1)),
				slog.Int("fin_year", finYear),
				slog.Int64("after", after),
				logging.WithError(retryErr),
			)
		},
	})

	contracts, err := retry.DoWithResult(ctx, retrier, func(runCtx context.Context) ([]contract.Contract, error) {
		if s.procurementClient == nil {
			return nil, fmt.Errorf("procurement client is not configured")
		}
		return s.procurementClient.FetchArchivalContracts(runCtx, filter)
	})
	if err != nil {
		return nil, fmt.Errorf("query archival contracts: %w", err)
	}

	return contracts, nil
}

func (s *IngestionService) fetchContractsByFinYearLoop(
	ctx context.Context,
	finYear int,
	progress *progressTracker,
) error {
	var after int64
	seenCursors := map[int64]struct{}{after: {}}

	for {
		if err := ctx.Err(); err != nil {
			s.logger.InfoContext(ctx, "Fin year sync canceled", slog.Int("fin_year", finYear))
			return err
		}

		contracts, err := s.fetchBatchByFinYear(ctx, finYear, after)
		if err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if len(contracts) == 0 {
			s.logger.InfoContext(ctx, "No more contracts to fetch",
				slog.Int("fin_year", finYear),
				slog.Int("total_synced", progress.total()))
			return nil
		}

		if err = s.SaveContracts(ctx, contracts); err != nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				return ctxErr
			}
			return fmt.Errorf("save contracts: %w", err)
		}
		if err = ctx.Err(); err != nil {
			return err
		}

		count := len(contracts)
		progress.add(count)

		nextAfter := contracts[count-1].ID
		if nextAfter == after {
			return fmt.Errorf(
				"pagination cursor did not advance: previous_after=%d, next_after=%d",
				after,
				nextAfter,
			)
		}
		if _, exists := seenCursors[nextAfter]; exists {
			return fmt.Errorf("pagination cursor loop detected: next_after=%d", nextAfter)
		}

		after = nextAfter
		seenCursors[after] = struct{}{}
	}
}

func (s *IngestionService) FetchAndSaveContractsPage(
	ctx context.Context,
	syncFrom time.Time,
	syncTo time.Time,
	cursorAfter int64,
) (SyncPageResult, error) {
	const op = "contract.Service.FetchAndSaveContractsPage"

	dateFilter := []string{
		syncFrom.Format("2006-01-02"),
		syncTo.Format("2006-01-02"),
	}

	contracts, err := s.fetchBatchByDate(ctx, dateFilter, cursorAfter)
	if err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: fetch batch: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: fetch batch: %w", op, err)
	}
	if len(contracts) == 0 {
		return SyncPageResult{Done: true}, nil
	}

	if err = s.SaveContracts(ctx, contracts); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: save contracts: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: save contracts: %w", op, err)
	}

	nextCursor := contracts[len(contracts)-1].ID
	if nextCursor == cursorAfter {
		return SyncPageResult{}, fmt.Errorf(
			"%s: pagination cursor did not advance: cursor_after=%d",
			op,
			cursorAfter,
		)
	}

	return SyncPageResult{
		NextCursor:         nextCursor,
		Synced:             len(contracts),
		TrdBuyIDs:          s.collectUniqueTrdBuyIDs(contracts),
		TenderObservations: collectTenderObservations(contracts),
	}, nil
}

func (s *IngestionService) FetchAndSaveArchivalContractsPage(
	ctx context.Context,
	finYear int,
	cursorAfter int64,
) (SyncPageResult, error) {
	const op = "contract.Service.FetchAndSaveArchivalContractsPage"

	contracts, err := s.fetchArchivalBatchByFinYear(ctx, finYear, cursorAfter)
	if err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: fetch batch: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: fetch batch: %w", op, err)
	}
	if len(contracts) == 0 {
		return SyncPageResult{Done: true}, nil
	}

	if err = s.SaveContracts(ctx, contracts); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: save contracts: %w", op, err)
	}
	if err = ctx.Err(); err != nil {
		return SyncPageResult{}, fmt.Errorf("%s: save contracts: %w", op, err)
	}

	nextCursor := contracts[len(contracts)-1].ID
	if nextCursor == cursorAfter {
		return SyncPageResult{}, fmt.Errorf(
			"%s: pagination cursor did not advance: cursor_after=%d",
			op,
			cursorAfter,
		)
	}

	return SyncPageResult{
		NextCursor:         nextCursor,
		Synced:             len(contracts),
		TrdBuyIDs:          s.collectUniqueTrdBuyIDs(contracts),
		TenderObservations: collectTenderObservations(contracts),
	}, nil
}

type progressTracker struct {
	mu sync.Mutex

	totalSynced int
	batchSynced int
	done        chan struct{}
}

func (p *progressTracker) add(count int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.totalSynced += count
	p.batchSynced += count
}

func (p *progressTracker) total() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.totalSynced
}

func (p *progressTracker) takeBatch() (int, int) {
	p.mu.Lock()
	defer p.mu.Unlock()

	batchSynced := p.batchSynced
	p.batchSynced = 0
	return batchSynced, p.totalSynced
}

func (s *IngestionService) initProgressTracker(ctx context.Context) *progressTracker {
	progress := &progressTracker{
		done: make(chan struct{}),
	}

	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				batchSynced, totalSynced := progress.takeBatch()
				if batchSynced > 0 {
					s.logger.InfoContext(ctx, "Progress update",
						slog.Int("synced_last_minute", batchSynced),
						slog.Int("total_synced", totalSynced))
				}
			case <-progress.done:
				return
			}
		}
	}()

	return progress
}
