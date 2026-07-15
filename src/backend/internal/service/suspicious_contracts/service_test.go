package suspiciouscontracts

import (
	"context"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
)

func TestRecalculateScoresRunsActivePipelineInOrder(t *testing.T) {
	repo := &recalculationRepositoryStub{}
	cfg := config.ConfigSuspiciousContracts{
		History: config.ConfigSuspiciousContractsHistory{RetentionDays: 45},
	}
	service := NewService(repo, cfg)

	if err := service.RecalculateScores(context.Background()); err != nil {
		t.Fatalf("recalculate scores: %v", err)
	}
	want := []string{"weights", "scores", "cleanup", "refresh"}
	if len(repo.calls) != len(want) {
		t.Fatalf("unexpected pipeline calls: got %v want %v", repo.calls, want)
	}
	for idx := range want {
		if repo.calls[idx] != want[idx] {
			t.Fatalf("unexpected pipeline order: got %v want %v", repo.calls, want)
		}
	}
	if repo.cleanupDays != cfg.History.RetentionDays {
		t.Fatalf("cleanup retention mismatch: got %d want %d", repo.cleanupDays, cfg.History.RetentionDays)
	}
}

type recalculationRepositoryStub struct {
	Repository
	calls       []string
	cleanupDays int
}

func (s *recalculationRepositoryStub) RecalculateWeights(context.Context, config.ConfigSuspiciousContracts) error {
	s.calls = append(s.calls, "weights")
	return nil
}

func (s *recalculationRepositoryStub) RecalculateScores(context.Context, config.ConfigSuspiciousContracts) error {
	s.calls = append(s.calls, "scores")
	return nil
}

func (s *recalculationRepositoryStub) CleanupHistory(_ context.Context, keepDays int) error {
	s.calls = append(s.calls, "cleanup")
	s.cleanupDays = keepDays
	return nil
}

func (s *recalculationRepositoryStub) RefreshCompanyRiskView(context.Context) error {
	s.calls = append(s.calls, "refresh")
	return nil
}
