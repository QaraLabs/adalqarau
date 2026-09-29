package suspiciouscontracts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

const defaultStaleAfter = 2 * time.Hour

type Repository interface {
	CaptureRecalculationGeneration(ctx context.Context) (int64, error)
	CompleteRecalculationGeneration(ctx context.Context, generation int64) error
	RecalculateScores(ctx context.Context, cfg config.ConfigSuspiciousContracts) error
	CleanupHistory(ctx context.Context, keepDays int) error
	RefreshCompanyRiskView(ctx context.Context) error
	ScoringBackfillInProgress(ctx context.Context) (bool, error)
	ListContracts(
		ctx context.Context,
		filter suspicious_contracts.ListFilter,
		preventiveStatusIDs []int64,
		finalStatusIDs []int64,
	) ([]suspicious_contracts.Contract, int64, *time.Time, error)
	ListExportBatch(context.Context, suspicious_contracts.ListFilter, []int64, int64, int32, []int64, []int64) ([]suspicious_contracts.Contract, error)
	GetScoreHistory(
		ctx context.Context,
		contractID int64,
		fromDate *time.Time,
		toDate *time.Time,
		limit int,
		allowedRegionIDs []int64,
	) ([]suspicious_contracts.ScoreHistoryPoint, error)
	GetExecutionDetails(context.Context, int64, []int64) (suspicious_contracts.ExecutionDetails, error)
	GetIndicatorWeights(
		ctx context.Context,
		cfg config.ConfigSuspiciousContracts,
	) ([]suspicious_contracts.IndicatorWeightInfo, error)
	ListFilterOptions(ctx context.Context) ([]int32, []string, error)
}

type Service struct {
	repo Repository
	cfg  config.ConfigSuspiciousContracts
}

func NewService(repo Repository, cfg config.ConfigSuspiciousContracts) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) ListFilterOptions(ctx context.Context) ([]int32, []string, error) {
	return s.repo.ListFilterOptions(ctx)
}

func (s *Service) ScoringBackfillInProgress(ctx context.Context) (bool, error) {
	return s.repo.ScoringBackfillInProgress(ctx)
}

func (s *Service) RecalculateScores(ctx context.Context) error {
	const op = "suspicious_contracts.Service.RecalculateScores"
	generation, err := s.repo.CaptureRecalculationGeneration(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	err = s.repo.RecalculateScores(ctx, s.cfg)
	pending := errors.Is(err, suspicious_contracts.ErrRecalculationPending)
	if err != nil && !pending {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.repo.CleanupHistory(ctx, s.cfg.History.RetentionDays); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.repo.RefreshCompanyRiskView(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if pending {
		return nil
	}
	if err = s.repo.CompleteRecalculationGeneration(ctx, generation); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) ListExportBatch(
	ctx context.Context,
	filter suspicious_contracts.ListFilter,
	allowedRegionIDs []int64,
	afterID int64,
	limit int32,
) ([]suspicious_contracts.Contract, error) {
	preventiveStatusIDs := make([]int64, 0, len(s.cfg.PreventiveStatusIds))
	for _, id := range s.cfg.PreventiveStatusIds {
		preventiveStatusIDs = append(preventiveStatusIDs, int64(id))
	}
	finalStatusIDs := make([]int64, 0, len(s.cfg.FinalStatusIds))
	for _, id := range s.cfg.FinalStatusIds {
		finalStatusIDs = append(finalStatusIDs, int64(id))
	}
	items, err := s.repo.ListExportBatch(ctx, filter, allowedRegionIDs, afterID, limit, preventiveStatusIDs, finalStatusIDs)
	if err != nil {
		return nil, fmt.Errorf("suspicious_contracts.Service.ListExportBatch: %w", err)
	}
	return items, nil
}

func (s *Service) ListContracts(
	ctx context.Context,
	filter suspicious_contracts.ListFilter,
) ([]suspicious_contracts.Contract, int64, *time.Time, bool, error) {
	const op = "suspicious_contracts.Service.ListContracts"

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
			if _, ok := allowed[id]; !ok {
				return nil, 0, nil, false, fmt.Errorf(
					"%w: %d",
					suspicious_contracts.ErrUnknownStatusID,
					id,
				)
			}
			statusIDs = append(statusIDs, id)
		}
		filter.StatusIDs = statusIDs
	}

	items, total, freshness, err := s.repo.ListContracts(
		ctx,
		filter,
		preventiveStatusIDs,
		finalStatusIDs,
	)
	if err != nil {
		return nil, 0, nil, false, fmt.Errorf("%s: %w", op, err)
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
	const op = "suspicious_contracts.Service.GetScoreHistory"

	history, err := s.repo.GetScoreHistory(
		ctx,
		contractID,
		fromDate,
		toDate,
		limit,
		allowedRegionIDs,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return history, nil
}

func (s *Service) GetExecutionDetails(
	ctx context.Context,
	contractID int64,
	allowedRegionIDs []int64,
) (suspicious_contracts.ExecutionDetails, error) {
	details, err := s.repo.GetExecutionDetails(ctx, contractID, allowedRegionIDs)
	if err != nil {
		return suspicious_contracts.ExecutionDetails{}, fmt.Errorf("suspicious_contracts.Service.GetExecutionDetails: %w", err)
	}
	return details, nil
}

func (s *Service) GetIndicatorWeights(
	ctx context.Context,
) ([]suspicious_contracts.IndicatorWeightInfo, error) {
	const op = "suspicious_contracts.Service.GetIndicatorWeights"

	weights, err := s.repo.GetIndicatorWeights(ctx, s.cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return weights, nil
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
