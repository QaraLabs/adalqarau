package sync_contracts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

// SyncProgressStore is the minimal interface for tracking sync progress per entity type.
type SyncProgressStore interface {
	GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error)
	UpdateLastSyncTime(ctx context.Context, entityType string, t time.Time) error
}

const (
	startYear      = 2016
	checkInterval  = 1 * time.Minute
	syncStepMonths = 1
	syncBuffer     = 3 * 24 * time.Hour // 3 days buffer to catch missed updates
)

type yearSyncer struct {
	ctx        context.Context
	year       int
	cfg        *config.Config
	service    *contract.Service
	store      SyncProgressStore
	entityType string
	yearStart  time.Time
	yearEnd    time.Time
}

func RunSyncContracts(
	ctx context.Context,
	cfg *config.Config,
	service *contract.Service,
	store SyncProgressStore,
) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		if ctx.Err() != nil {
			logger.Info(ctx, "Contract sync shutting down")
			return
		}

		if err := RunSyncContractsOnce(ctx, cfg, service, store); err != nil {
			logger.Error(ctx, "Contract sync iteration failed", logger.WithError(err))
		}

		select {
		case <-ctx.Done():
			logger.Info(ctx, "Contract sync shutting down")
			return
		case <-ticker.C:
		}
	}
}

func RunSyncContractsOnce(
	ctx context.Context,
	cfg *config.Config,
	service *contract.Service,
	store SyncProgressStore,
) error {
	currentYear := time.Now().UTC().Year()

	logger.Info(ctx, "Starting yearly contract sync",
		logger.WithInt("start_year", startYear),
		logger.WithInt("end_year", currentYear))

	var runErr error
	for year := startYear; year <= currentYear; year++ {
		syncer := &yearSyncer{
			ctx:        ctx,
			year:       year,
			cfg:        cfg,
			service:    service,
			store:      store,
			entityType: fmt.Sprintf("contract_%d", year),
			yearStart:  time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC),
			yearEnd:    time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC),
		}

		logger.Info(ctx, "Starting sync iteration",
			logger.WithInt("year", year),
			logger.WithString("entity_type", syncer.entityType))

		if err := syncer.syncIteration(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("year %d: %w", year, err))
		}
	}

	logger.Info(ctx, "All yearly sync iterations completed")

	return runErr
}

func (s *yearSyncer) syncIteration() error {
	lastSyncTime, err := s.store.GetLastSyncTime(s.ctx, s.entityType)
	if err != nil {
		logger.Error(s.ctx, "Failed to get last sync time",
			logger.WithInt("year", s.year),
			logger.WithError(err))
		return err
	}

	lastSyncTime = s.clampToYearStart(lastSyncTime)
	endDate := s.getEndDate()

	if !lastSyncTime.Before(endDate) {
		return s.restartYearCycle()
	}

	syncFrom := s.getSyncFrom(lastSyncTime)
	syncUntil := s.getSyncUntil(lastSyncTime, endDate)
	s.logSyncStart(syncFrom, syncUntil)

	if err = s.service.FetchContractsForDateRange(s.ctx, *s.cfg, syncFrom, syncUntil); err != nil {
		logger.Error(s.ctx, "Failed to sync contracts",
			logger.WithInt("year", s.year),
			logger.WithError(err))
		return err
	}

	if err = s.store.UpdateLastSyncTime(s.ctx, s.entityType, syncUntil); err != nil {
		logger.Error(s.ctx, "Failed to update sync time",
			logger.WithInt("year", s.year),
			logger.WithError(err))
		return err
	}

	logger.Info(s.ctx, "Sync iteration completed",
		logger.WithInt("year", s.year),
		logger.WithString("synced_to", syncUntil.Format("2006-01-02")))

	return nil
}

func (s *yearSyncer) clampToYearStart(t time.Time) time.Time {
	if t.Before(s.yearStart) {
		return s.yearStart
	}
	return t
}

func (s *yearSyncer) getEndDate() time.Time {
	if s.year == time.Now().UTC().Year() {
		return time.Now().UTC()
	}
	return s.yearEnd
}

func (s *yearSyncer) restartYearCycle() error {
	if err := s.store.UpdateLastSyncTime(s.ctx, s.entityType, s.yearStart); err != nil {
		logger.Error(s.ctx, "Failed to restart yearly sync cycle",
			logger.WithInt("year", s.year),
			logger.WithError(err))
		return err
	}

	logger.Info(s.ctx, "Yearly sync cycle restarted",
		logger.WithInt("year", s.year),
		logger.WithString("restarted_from", s.yearStart.Format("2006-01-02")))

	return nil
}

func (s *yearSyncer) getSyncFrom(lastSyncTime time.Time) time.Time {
	syncFrom := lastSyncTime.Add(-syncBuffer)
	if syncFrom.Before(s.yearStart) {
		return s.yearStart
	}
	return syncFrom
}

func (s *yearSyncer) getSyncUntil(lastSyncTime, endDate time.Time) time.Time {
	syncUntil := lastSyncTime.AddDate(0, syncStepMonths, 0)
	if syncUntil.After(endDate) {
		return endDate
	}
	return syncUntil
}

func (s *yearSyncer) logSyncStart(syncFrom, endDate time.Time) {
	logger.Info(s.ctx, "Syncing contracts",
		logger.WithInt("year", s.year),
		logger.WithString("from", syncFrom.Format("2006-01-02")),
		logger.WithString("to", endDate.Format("2006-01-02")))
}
