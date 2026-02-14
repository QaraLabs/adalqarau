package sync_contracts

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/DACA-Project/daca/src/backend/config"
	contractrepo "github.com/DACA-Project/daca/src/backend/internal/repository/contract"
	serviceconfigrepo "github.com/DACA-Project/daca/src/backend/internal/repository/serviceconfig"
	"github.com/DACA-Project/daca/src/backend/internal/service/contract"
	"github.com/DACA-Project/daca/src/backend/internal/tools/database"
	"github.com/DACA-Project/daca/src/backend/internal/tools/logger"
)

const (
	startYear     = 2016
	checkInterval = 1 * time.Minute
	syncBuffer    = 3 * 24 * time.Hour // 3 days buffer to catch missed updates
)

type yearSyncer struct {
	ctx        context.Context
	year       int
	cfg        *config.Config
	service    *contract.Service
	repo       *contractrepo.Repository
	entityType string
	yearStart  time.Time
	yearEnd    time.Time
	ticker     *time.Ticker
	limiter    chan struct{}
}

// RunSyncContracts runs the contract sync as a long-running process.
// It spawns a goroutine for each year from 2016 to current year, and each goroutine
// syncs contracts for its year independently, tracking progress in cron_info.
func RunSyncContracts(ctx context.Context, cfg *config.Config, pool database.DBPool) {
	contractRepo := contractrepo.NewContractRepository(pool)
	configRepo := serviceconfigrepo.NewRepository(pool)
	contractService := contract.NewContractService(contractRepo, configRepo)
	currentYear := time.Now().UTC().Year()

	logger.Info(ctx, "Starting yearly contract sync",
		logger.WithInt("start_year", startYear),
		logger.WithInt("end_year", currentYear))

	syncLimiter := make(chan struct{}, 1)
	var wg sync.WaitGroup
	for year := startYear; year <= currentYear; year++ {
		wg.Add(1)
		go runYearSync(ctx, year, cfg, contractService, contractRepo, syncLimiter, &wg)
	}

	wg.Wait()
	logger.Info(ctx, "All yearly sync goroutines completed")
}

func runYearSync(
	ctx context.Context,
	year int,
	cfg *config.Config,
	service *contract.Service,
	repo *contractrepo.Repository,
	limiter chan struct{},
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	syncer := &yearSyncer{
		ctx:        ctx,
		year:       year,
		cfg:        cfg,
		service:    service,
		repo:       repo,
		entityType: fmt.Sprintf("contract_%d", year),
		yearStart:  time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC),
		yearEnd:    time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC),
		ticker:     time.NewTicker(checkInterval),
		limiter:    limiter,
	}
	defer syncer.ticker.Stop()

	logger.Info(ctx, "Starting sync goroutine",
		logger.WithInt("year", year),
		logger.WithString("entity_type", syncer.entityType))

	syncer.run()
}

func (s *yearSyncer) run() {
	for {
		if s.isContextDone() {
			logger.Info(s.ctx, "Sync goroutine shutting down", logger.WithInt("year", s.year))
			return
		}

		_ = s.syncIteration()
		s.waitForNextCheck()
	}
}

func (s *yearSyncer) isContextDone() bool {
	select {
	case <-s.ctx.Done():
		return true
	default:
		return false
	}
}

func (s *yearSyncer) syncIteration() bool {
	lastSyncTime, err := s.repo.GetLastSyncTime(s.ctx, s.entityType)
	if err != nil {
		logger.Error(s.ctx, "Failed to get last sync time",
			logger.WithInt("year", s.year),
			logger.WithError(err))
		return false
	}

	lastSyncTime = s.clampToYearStart(lastSyncTime)
	endDate := s.getEndDate()

	if !lastSyncTime.Before(endDate) {
		return s.restartYearCycle()
	}

	syncFrom := s.getSyncFrom(lastSyncTime)
	s.logSyncStart(syncFrom, endDate)

	s.acquireSyncSlot()
	defer s.releaseSyncSlot()

	if err = s.service.FetchContractsForDateRange(s.ctx, *s.cfg, syncFrom, endDate); err != nil {
		logger.Error(s.ctx, "Failed to sync contracts",
			logger.WithInt("year", s.year),
			logger.WithError(err))
		return false
	}

	if err = s.repo.UpdateLastSyncTime(s.ctx, s.entityType, endDate); err != nil {
		logger.Error(s.ctx, "Failed to update sync time",
			logger.WithInt("year", s.year),
			logger.WithError(err))
	}

	logger.Info(s.ctx, "Sync iteration completed",
		logger.WithInt("year", s.year),
		logger.WithString("synced_to", endDate.Format("2006-01-02")))

	return true
}

func (s *yearSyncer) acquireSyncSlot() {
	select {
	case s.limiter <- struct{}{}:
	case <-s.ctx.Done():
	}
}

func (s *yearSyncer) releaseSyncSlot() {
	select {
	case <-s.limiter:
	default:
	}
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

func (s *yearSyncer) restartYearCycle() bool {
	if err := s.repo.UpdateLastSyncTime(s.ctx, s.entityType, s.yearStart); err != nil {
		logger.Error(s.ctx, "Failed to restart yearly sync cycle",
			logger.WithInt("year", s.year),
			logger.WithError(err))
		return false
	}

	logger.Info(s.ctx, "Yearly sync cycle restarted",
		logger.WithInt("year", s.year),
		logger.WithString("restarted_from", s.yearStart.Format("2006-01-02")))

	return true
}

func (s *yearSyncer) getSyncFrom(lastSyncTime time.Time) time.Time {
	syncFrom := lastSyncTime.Add(-syncBuffer)
	if syncFrom.Before(s.yearStart) {
		return s.yearStart
	}
	return syncFrom
}

func (s *yearSyncer) logSyncStart(syncFrom, endDate time.Time) {
	logger.Info(s.ctx, "Syncing contracts",
		logger.WithInt("year", s.year),
		logger.WithString("from", syncFrom.Format("2006-01-02")),
		logger.WithString("to", endDate.Format("2006-01-02")))
}

func (s *yearSyncer) waitForNextCheck() {
	select {
	case <-s.ctx.Done():
	case <-s.ticker.C:
	}
}
