package suspiciouscontracts

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	suspicious_contracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

const defaultStaleAfter = 2 * time.Hour

// Repository reads the scored contracts.
type Repository interface {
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
	ListFilterOptions(ctx context.Context) ([]int32, []string, error)
	// LastUpdatedAt is when the scores served were computed, or nil before
	// the first computation.
	LastUpdatedAt(ctx context.Context) (*time.Time, error)
}

// ExecutionRepository reads how a contract was executed: its amendments,
// acts, and payments.
type ExecutionRepository interface {
	GetExecutionDetails(context.Context, int64, []int64) (suspicious_contracts.ExecutionDetails, error)
}

type Service struct {
	repo      Repository
	execution ExecutionRepository
	cfg       config.ConfigSuspiciousContracts
}

func NewService(repo Repository, execution ExecutionRepository, cfg config.ConfigSuspiciousContracts) *Service {
	return &Service{repo: repo, execution: execution, cfg: cfg}
}

func (s *Service) ListFilterOptions(ctx context.Context) ([]int32, []string, error) {
	return s.repo.ListFilterOptions(ctx)
}

func (s *Service) ScoringBackfillInProgress(ctx context.Context) (bool, error) {
	return s.repo.ScoringBackfillInProgress(ctx)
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
	details, err := s.execution.GetExecutionDetails(ctx, contractID, allowedRegionIDs)
	if err != nil {
		return suspicious_contracts.ExecutionDetails{}, fmt.Errorf("suspicious_contracts.Service.GetExecutionDetails: %w", err)
	}
	return details, nil
}

// GetIndicatorWeights returns the weights the priority score is computed
// with. They are the percentages of config.yaml as shares, the same values
// every build receives; the score has no price-deviation component.
func (s *Service) GetIndicatorWeights(
	ctx context.Context,
) ([]suspicious_contracts.IndicatorWeightInfo, error) {
	const op = "suspicious_contracts.Service.GetIndicatorWeights"

	computedAt, err := s.repo.LastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	var updatedAt time.Time
	if computedAt != nil {
		updatedAt = *computedAt
	}
	weights := s.cfg.Score.Weights
	items := []suspicious_contracts.IndicatorWeightInfo{
		{IndicatorID: "dumping_early_sum_increase", Label: "Демпинг и раннее увеличение суммы", BaseWeight: float64(weights.DumpingEarlySumIncrease) / 100},
		{IndicatorID: "fragmentation_risk", Label: "Повторные договоры пары", BaseWeight: float64(weights.FragmentationRisk) / 100},
		{IndicatorID: "link_concentration", Label: "Концентрация связей", BaseWeight: float64(weights.LinkConcentration) / 100},
		{IndicatorID: "low_competition", Label: "Низкая конкуренция", BaseWeight: float64(weights.LowCompetition) / 100},
		{IndicatorID: "price_deviation", Label: "Отклонение цены (не рассчитывается)"},
	}
	for index := range items {
		items[index].LearnedWeight = items[index].BaseWeight
		items[index].UpdatedAt = updatedAt
	}
	return items, nil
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
