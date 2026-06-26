package suspiciouscontracts

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RealtimeService struct {
	store *realtimeStore
	cfg   config.ConfigSuspiciousContracts
}

func NewRealtimeService(
	pool *pgxpool.Pool,
	cfg config.ConfigSuspiciousContracts,
) *RealtimeService {
	return &RealtimeService{
		store: newRealtimeStore(pool),
		cfg:   cfg,
	}
}

func (s *RealtimeService) RecalculateScores(ctx context.Context) error {
	const op = "suspicious_contracts.RealtimeService.RecalculateScores"

	if err := s.store.RecalculateWeights(ctx, s.cfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := s.store.RecalculateScores(ctx, s.cfg); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := s.store.CleanupHistory(ctx, s.cfg.History.RetentionDays); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := s.store.RefreshCompanyRiskView(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
