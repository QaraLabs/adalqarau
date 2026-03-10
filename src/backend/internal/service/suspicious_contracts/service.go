package suspicious_contracts

import (
	"context"
	"time"

	"github.com/DACA-Project/daca/src/backend/config"
	"github.com/DACA-Project/daca/src/backend/internal/model/suspicious_contracts"
)

const defaultStaleAfter = 2 * time.Hour

type Repository interface {
	RecalculateScores(ctx context.Context, cfg config.ConfigSuspiciousContracts) error
	CleanupHistory(ctx context.Context, keepDays int) error
	ListContracts(
		ctx context.Context,
		filter suspicious_contracts.ListFilter,
		preventiveStatusIDs []int64,
		finalStatusIDs []int64,
	) ([]suspicious_contracts.Contract, int64, *time.Time, error)
	GetScoreHistory(
		ctx context.Context,
		contractID int64,
		fromDate *time.Time,
		toDate *time.Time,
		limit int,
		allowedRegionIDs []int64,
	) ([]suspicious_contracts.ScoreHistoryPoint, error)
}

type Service struct {
	repo Repository
	cfg  config.ConfigSuspiciousContracts
}

func NewService(repo Repository, cfg config.ConfigSuspiciousContracts) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) RecalculateScores(ctx context.Context) error {
	if err := s.repo.RecalculateScores(ctx, s.cfg); err != nil {
		return err
	}
	return s.repo.CleanupHistory(ctx, s.cfg.History.RetentionDays)
}

func (s *Service) ListContracts(
	ctx context.Context,
	filter suspicious_contracts.ListFilter,
) ([]suspicious_contracts.Contract, int64, *time.Time, bool, error) {
	preventiveStatusIDs := make([]int64, 0, len(s.cfg.PreventiveStatusIds))
	for _, id := range s.cfg.PreventiveStatusIds {
		preventiveStatusIDs = append(preventiveStatusIDs, int64(id))
	}

	finalStatusIDs := make([]int64, 0, len(s.cfg.FinalStatusIds))
	for _, id := range s.cfg.FinalStatusIds {
		finalStatusIDs = append(finalStatusIDs, int64(id))
	}

	if len(filter.StatusIDs) > 0 && len(preventiveStatusIDs) > 0 {
		allowed := make(map[int64]struct{}, len(preventiveStatusIDs))
		for _, id := range preventiveStatusIDs {
			allowed[id] = struct{}{}
		}

		statusIDs := make([]int64, 0, len(filter.StatusIDs))
		for _, id := range filter.StatusIDs {
			if _, ok := allowed[id]; ok {
				statusIDs = append(statusIDs, id)
			}
		}
		filter.StatusIDs = statusIDs

		if len(filter.StatusIDs) == 0 {
			return []suspicious_contracts.Contract{}, 0, nil, false, nil
		}
	}

	items, total, freshness, err := s.repo.ListContracts(
		ctx,
		filter,
		preventiveStatusIDs,
		finalStatusIDs,
	)
	if err != nil {
		return nil, 0, nil, false, err
	}
	if freshness == nil {
		return items, total, nil, true, nil
	}
	stale := time.Since(*freshness) > parseDurationOrDefault(s.cfg.StaleAfter, defaultStaleAfter)
	return items, total, freshness, stale, nil
}

func (s *Service) GetScoreHistory(
	ctx context.Context,
	contractID int64,
	fromDate *time.Time,
	toDate *time.Time,
	limit int,
	allowedRegionIDs []int64,
) ([]suspicious_contracts.ScoreHistoryPoint, error) {
	return s.repo.GetScoreHistory(ctx, contractID, fromDate, toDate, limit, allowedRegionIDs)
}

func parseDurationOrDefault(raw string, fallback time.Duration) time.Duration {
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}
