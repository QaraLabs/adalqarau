package activetenders

import (
	"context"
	"fmt"
	"strconv"
	"time"

	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/active_tenders"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	serviceconfigmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

const (
	defaultPageSize    = 25
	maxPageSize        = 100
	owsPageSize        = 200
	defaultLookback    = 365
	defaultMaxPages    = 100
	defaultHistoryDays = 1095
)

type Repository interface {
	List(context.Context, int64, int32, int32, []int32, bool) ([]model.Tender, error)
	ReplaceWindow(context.Context, time.Time, []model.Tender) error
}

type Source interface {
	FetchActiveTendersPage(context.Context, time.Time, time.Time, int64) (model.Page, error)
}

type Config interface {
	GetByKey(context.Context, string) (*serviceconfigmodel.ServiceConfig, error)
}

// IngestionMarker records that facts are changing, so the nightly build runs.
type IngestionMarker interface {
	BumpIngestionGeneration(context.Context) error
}

type Service struct {
	repository Repository
	config     Config
	marker     IngestionMarker
}

func NewService(repository Repository, config Config, marker IngestionMarker) *Service {
	return &Service{repository: repository, config: config, marker: marker}
}

func (s *Service) List(ctx context.Context, regions region.Regions, after int64, pageSize int32) ([]model.Tender, *int64, error) {
	if after < 0 {
		return nil, nil, fmt.Errorf("after_id must not be negative")
	}
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	historyDays, err := s.intConfig(ctx, "active_tenders_history_days", defaultHistoryDays)
	if err != nil {
		return nil, nil, err
	}
	regionIDs, allRegions := regions.AccessFilterInt32s()
	rows, err := s.repository.List(ctx, after, pageSize+1, int32(historyDays), regionIDs, allRegions)
	if err != nil {
		return nil, nil, err
	}
	var next *int64
	if len(rows) > int(pageSize) {
		value := rows[pageSize-1].ID
		next = &value
		rows = rows[:pageSize]
	}
	return rows, next, nil
}

func (s *Service) Sync(ctx context.Context, source Source, now time.Time) (int, error) {
	lookback, err := s.intConfig(ctx, "active_tenders_sync_lookback_days", defaultLookback)
	if err != nil {
		return 0, err
	}
	maxPages, err := s.intConfig(ctx, "active_tenders_sync_max_pages", defaultMaxPages)
	if err != nil {
		return 0, err
	}
	if lookback <= 0 || maxPages <= 0 {
		return 0, fmt.Errorf("active tender sync limits must be positive")
	}
	windowStart := now.AddDate(0, 0, -lookback)
	all := make([]model.Tender, 0, min(maxPages*owsPageSize, 10000))
	var after int64
	seen := map[int64]struct{}{0: {}}
	completed := false
	for range maxPages {
		page, fetchErr := source.FetchActiveTendersPage(ctx, windowStart, now, after)
		if fetchErr != nil {
			return 0, fetchErr
		}
		all = append(all, page.Tenders...)
		if !page.HasMore {
			completed = true
			break
		}
		last := page.NextAfter
		// OWS cursors are the last raw ID, not an ascending sequence.
		if _, repeated := seen[last]; last <= 0 || repeated {
			return 0, fmt.Errorf("OWS active tender cursor did not advance: previous_after=%d, next_after=%d", after, last)
		}
		after = last
		seen[last] = struct{}{}
	}
	if !completed {
		return 0, fmt.Errorf("active tender sync reached configured page limit")
	}
	if err = s.marker.BumpIngestionGeneration(ctx); err != nil {
		return 0, fmt.Errorf("mark ingestion: %w", err)
	}
	if err = s.repository.ReplaceWindow(ctx, windowStart, all); err != nil {
		return 0, err
	}
	if err = s.marker.BumpIngestionGeneration(ctx); err != nil {
		return 0, fmt.Errorf("mark ingestion: %w", err)
	}
	return len(all), nil
}

func (s *Service) intConfig(ctx context.Context, key string, fallback int) (int, error) {
	cfg, err := s.config.GetByKey(ctx, key)
	if err != nil {
		return 0, fmt.Errorf("get %s: %w", key, err)
	}
	value, err := strconv.Atoi(cfg.Value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	if value <= 0 {
		return fallback, nil
	}
	return value, nil
}
