package suspiciouscontracts

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	context_info "github.com/QaraLabs/adalqarau/src/backend/internal/tools/context_info"
)

const defaultStaleAfter = 2 * time.Hour

type Repository interface {
	CaptureRecalculationGeneration(ctx context.Context) (int64, error)
	CompleteRecalculationGeneration(ctx context.Context, generation int64) error
	RecalculateScores(ctx context.Context, cfg config.ConfigSuspiciousContracts) error
	RecalculateWeights(ctx context.Context, cfg config.ConfigSuspiciousContracts) error
	CleanupHistory(ctx context.Context, keepDays int) error
	RefreshCompanyRiskView(ctx context.Context) error
	ListContracts(
		ctx context.Context,
		filter suspicious_contracts.ListFilter,
		preventiveStatusIDs []int64,
		finalStatusIDs []int64,
	) ([]suspicious_contracts.Contract, int64, *time.Time, error)
	ListExportBatch(context.Context, []int64, int64, int32, []int64, []int64) ([]suspicious_contracts.Contract, error)
	GetScoreHistory(
		ctx context.Context,
		contractID int64,
		fromDate *time.Time,
		toDate *time.Time,
		limit int,
		allowedRegionIDs []int64,
	) ([]suspicious_contracts.ScoreHistoryPoint, error)
	SetContractVerdict(
		ctx context.Context,
		update suspicious_contracts.ContractVerdictUpdate,
	) error
	EnsureContractAccess(
		ctx context.Context,
		contractID int64,
		allowedRegionIDs []int64,
	) error
	GetContractByID(
		ctx context.Context,
		contractID int64,
		allowedRegionIDs []int64,
	) (*suspicious_contracts.Contract, error)
	GetIndicatorWeights(
		ctx context.Context,
		cfg config.ConfigSuspiciousContracts,
	) ([]suspicious_contracts.IndicatorWeightInfo, error)
	ResetIndicatorWeight(
		ctx context.Context,
		indicatorID string,
		cfg config.ConfigSuspiciousContracts,
	) (*suspicious_contracts.IndicatorWeightInfo, error)
}

type Service struct {
	repo             Repository
	cfg              config.ConfigSuspiciousContracts
	lifecycleBarrier LifecycleBarrier
}

type LifecycleBarrier interface {
	AcquireExclusive(context.Context) (func() error, error)
}

func NewService(repo Repository, cfg config.ConfigSuspiciousContracts) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) WithE2ELifecycleBarrier(barrier LifecycleBarrier) *Service {
	s.lifecycleBarrier = barrier
	return s
}

func (s *Service) RecalculateScores(ctx context.Context) (err error) {
	const op = "suspicious_contracts.Service.RecalculateScores"
	release, err := s.acquireLearningBarrier(ctx, op)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, release())
	}()

	generation, err := s.repo.CaptureRecalculationGeneration(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.repo.RecalculateWeights(ctx, s.cfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.repo.RecalculateScores(ctx, s.cfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.repo.CleanupHistory(ctx, s.cfg.History.RetentionDays); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.repo.RefreshCompanyRiskView(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err = s.repo.CompleteRecalculationGeneration(ctx, generation); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Service) ListExportBatch(
	ctx context.Context,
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
	items, err := s.repo.ListExportBatch(ctx, allowedRegionIDs, afterID, limit, preventiveStatusIDs, finalStatusIDs)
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

func (s *Service) SetContractVerdict(
	ctx context.Context,
	update suspicious_contracts.ContractVerdictUpdate,
	allowedRegionIDs []int64,
) (contract *suspicious_contracts.Contract, err error) {
	const op = "suspicious_contracts.Service.SetContractVerdict"

	if err = s.repo.EnsureContractAccess(ctx, update.ContractID, allowedRegionIDs); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	shouldLearn := !context_info.IsE2E(ctx) &&
		(update.Verdict == suspicious_contracts.ContractVerdictDone ||
			update.Verdict == suspicious_contracts.ContractVerdictCancelled)
	release := func() error { return nil }
	if shouldLearn {
		release, err = s.acquireLearningBarrier(ctx, op)
		if err != nil {
			return nil, err
		}
	}
	defer func() {
		err = errors.Join(err, release())
	}()
	if err = s.repo.SetContractVerdict(ctx, update); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	if shouldLearn {
		if err = s.repo.RecalculateWeights(ctx, s.cfg); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if os.Getenv("SUSPICIOUS_CONTRACTS_SYNC_SCORE_RECALC_AFTER_VERDICT") == "1" {
			if err = s.repo.RecalculateScores(ctx, s.cfg); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
		}
	}
	contract, err = s.repo.GetContractByID(ctx, update.ContractID, allowedRegionIDs)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return contract, nil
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

func (s *Service) ResetIndicatorWeight(
	ctx context.Context,
	indicatorID string,
) (item *suspicious_contracts.IndicatorWeightInfo, err error) {
	const op = "suspicious_contracts.Service.ResetIndicatorWeight"
	release, err := s.acquireLearningBarrier(ctx, op)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, release())
	}()

	item, err = s.repo.ResetIndicatorWeight(ctx, indicatorID, s.cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return item, nil
}

func (s *Service) acquireLearningBarrier(
	ctx context.Context,
	op string,
) (func() error, error) {
	if s.lifecycleBarrier == nil {
		return func() error { return nil }, nil
	}
	release, err := s.lifecycleBarrier.AcquireExclusive(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: acquire E2E lifecycle barrier: %w", op, err)
	}
	return release, nil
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
