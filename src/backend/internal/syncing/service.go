package syncing

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
)

// archivalSyncStartYear is the first financial year the archival backfill
// covers.
const archivalSyncStartYear = 2016

// Watermark is where the previous incremental window ended.
type Watermark interface {
	GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error)
	UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error
}

// ContractIngestion fetches one page from the procurement source and stores
// it. Storing a page again is safe, so a page repeated after a failure costs
// only the request.
type ContractIngestion interface {
	FetchAndSaveContractsPage(context.Context, time.Time, time.Time, int64) (syncpipeline.SyncPageResult, error)
	FetchAndSaveArchivalContractsPage(context.Context, int, int64) (syncpipeline.SyncPageResult, error)
	FetchAndSaveTenderParticipantsByTrdBuyID(context.Context, int64) error
}

// ArchivalProgress keeps how far the backfill of each financial year reached.
type ArchivalProgress interface {
	EnsureArchivalYears(ctx context.Context, startYear, endYear int) error
	IncompleteArchivalYears(ctx context.Context) ([]int, error)
	ArchivalCursor(ctx context.Context, finYear int) (cursor int64, completed bool, err error)
	SaveArchivalCursor(ctx context.Context, finYear int, cursor int64, synced int) error
	CompleteArchivalYear(ctx context.Context, finYear int) error
}

// Observed receives the tenders a stored page refers to, before the page's
// progress is saved, so a tender is never lost to a saved page.
type Observed func(context.Context, []syncpipeline.TenderObservation) error

type Service struct {
	logger    *slog.Logger
	cfgRepo   ConfigRepository
	watermark Watermark
	archival  ArchivalProgress
	ingestion ContractIngestion
}

func NewService(
	logger *slog.Logger,
	cfgRepo ConfigRepository,
	watermark Watermark,
	archival ArchivalProgress,
	ingestion ContractIngestion,
) *Service {
	return &Service{
		logger:    logging.Required(logger),
		cfgRepo:   cfgRepo,
		watermark: watermark,
		archival:  archival,
		ingestion: ingestion,
	}
}

// Window is one incremental synchronization: the calendar dates of source
// updates it covers, both inclusive, and how far its stored pages reach. The
// job running it keeps it between attempts, so a retry continues after the
// last stored page.
type Window struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	// ChunkFrom is the first date of the chunk being fetched. The source is
	// queried a few days at a time; one query over weeks pages too slowly.
	ChunkFrom time.Time `json:"chunk_from"`
	// After is the source cursor within that chunk.
	After  int64 `json:"after"`
	Synced int   `json:"synced"`
}

// PlanWindow covers every update since the previous window ended, with a few
// days of overlap for updates the source publishes late.
func (s *Service) PlanWindow(ctx context.Context, now time.Time) (Window, error) {
	lastSync, err := s.watermark.GetLastSyncTime(ctx, contractEntityType)
	if err != nil {
		return Window{}, fmt.Errorf("get last sync time: %w", err)
	}
	from := calendarDate(lastSync.AddDate(0, 0, -syncBufferDays))
	return Window{From: from, To: calendarDate(now), ChunkFrom: from}, nil
}

// SyncWindow fetches the rest of the window and calls checkpoint after every
// stored page and every finished chunk. The window's end becomes the next
// window's start only once every page of it is stored.
func (s *Service) SyncWindow(
	ctx context.Context,
	window Window,
	observed Observed,
	checkpoint func(context.Context, Window) error,
) error {
	chunkDays, err := s.chunkDays(ctx)
	if err != nil {
		return err
	}
	for !window.ChunkFrom.After(window.To) {
		chunkTo := window.ChunkFrom.AddDate(0, 0, chunkDays-1)
		if chunkTo.After(window.To) {
			chunkTo = window.To
		}
		for {
			page, pageErr := s.ingestion.FetchAndSaveContractsPage(ctx, window.ChunkFrom, chunkTo, window.After)
			if pageErr != nil {
				return fmt.Errorf("contracts updated %s to %s: %w",
					window.ChunkFrom.Format(time.DateOnly), chunkTo.Format(time.DateOnly), pageErr)
			}
			if page.Done {
				break
			}
			if err = observed(ctx, tenderObservations(page)); err != nil {
				return fmt.Errorf("record observed tenders: %w", err)
			}
			window.After = page.NextCursor
			window.Synced += page.Synced
			if err = checkpoint(ctx, window); err != nil {
				return fmt.Errorf("save window progress: %w", err)
			}
		}
		window.ChunkFrom = chunkTo.AddDate(0, 0, 1)
		window.After = 0
		if err = checkpoint(ctx, window); err != nil {
			return fmt.Errorf("save window progress: %w", err)
		}
	}
	if err = s.watermark.UpdateLastSyncTime(ctx, contractEntityType, window.To); err != nil {
		return err
	}
	s.logger.InfoContext(ctx, "Contract sync window completed",
		slog.String("from", window.From.Format(time.DateOnly)),
		slog.String("to", window.To.Format(time.DateOnly)),
		slog.Int("contracts", window.Synced))
	return nil
}

// IncompleteArchivalYears returns the financial years whose backfill has not
// finished, adding the years that started since the last call.
func (s *Service) IncompleteArchivalYears(ctx context.Context, now time.Time) ([]int, error) {
	if err := s.archival.EnsureArchivalYears(ctx, archivalSyncStartYear, now.UTC().Year()); err != nil {
		return nil, err
	}
	return s.archival.IncompleteArchivalYears(ctx)
}

// SyncArchivalYear backfills a financial year from where it stopped, page by
// page, until the year is complete or the budget is spent. It reports whether
// the year is complete.
func (s *Service) SyncArchivalYear(
	ctx context.Context,
	finYear int,
	budget time.Duration,
	observed Observed,
) (bool, error) {
	cursor, completed, err := s.archival.ArchivalCursor(ctx, finYear)
	if err != nil || completed {
		return completed, err
	}
	deadline := time.Now().Add(budget)
	for time.Now().Before(deadline) {
		page, pageErr := s.ingestion.FetchAndSaveArchivalContractsPage(ctx, finYear, cursor)
		if pageErr != nil {
			return false, fmt.Errorf("archival contracts of %d: %w", finYear, pageErr)
		}
		if page.Done {
			if err = s.archival.CompleteArchivalYear(ctx, finYear); err != nil {
				return false, err
			}
			s.logger.InfoContext(ctx, "Archival contract sync completed", slog.Int("fin_year", finYear))
			return true, nil
		}
		if err = observed(ctx, tenderObservations(page)); err != nil {
			return false, fmt.Errorf("record observed tenders: %w", err)
		}
		if err = s.archival.SaveArchivalCursor(ctx, finYear, page.NextCursor, page.Synced); err != nil {
			return false, err
		}
		cursor = page.NextCursor
	}
	return false, nil
}

// SyncTenderParticipants fetches and stores the participants of one tender.
func (s *Service) SyncTenderParticipants(ctx context.Context, trdBuyID int64) error {
	if err := s.ingestion.FetchAndSaveTenderParticipantsByTrdBuyID(ctx, trdBuyID); err != nil {
		return fmt.Errorf("participants of tender %d: %w", trdBuyID, err)
	}
	return nil
}

func (s *Service) chunkDays(ctx context.Context) (int, error) {
	cfg, err := s.cfgRepo.GetBusinessConfig(ctx)
	if err != nil {
		return 0, fmt.Errorf("get business config: %w", err)
	}
	if cfg.ContractSyncChunkDays <= 0 {
		return serviceconfig.DefaultContractSyncChunkDays, nil
	}
	return cfg.ContractSyncChunkDays, nil
}

// tenderObservations returns every tender a page refers to, with the source
// update that made it observed when the page carries one.
func tenderObservations(result syncpipeline.SyncPageResult) []syncpipeline.TenderObservation {
	observations := append([]syncpipeline.TenderObservation(nil), result.TenderObservations...)
	seen := make(map[int64]struct{}, len(observations))
	for _, observation := range observations {
		seen[observation.TrdBuyID] = struct{}{}
	}
	for _, id := range result.TrdBuyIDs {
		if _, exists := seen[id]; exists {
			continue
		}
		observations = append(observations, syncpipeline.TenderObservation{TrdBuyID: id})
	}
	return observations
}

func calendarDate(value time.Time) time.Time {
	value = value.UTC()
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}
