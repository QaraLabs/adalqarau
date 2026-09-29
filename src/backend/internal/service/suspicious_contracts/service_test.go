package suspiciouscontracts

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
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
	want := []string{"capture", "scores", "cleanup", "refresh", "complete"}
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

func TestRecalculateScoresLeavesCapturedGenerationPendingAfterFailure(t *testing.T) {
	expected := errors.New("score recalculation failed")
	repo := &recalculationRepositoryStub{scoreErr: expected}
	service := NewService(repo, config.ConfigSuspiciousContracts{})

	err := service.RecalculateScores(t.Context())
	if !errors.Is(err, expected) {
		t.Fatalf("recalculate scores error = %v, want %v", err, expected)
	}
	want := []string{"capture", "scores"}
	if len(repo.calls) != len(want) {
		t.Fatalf("calls = %v, want %v", repo.calls, want)
	}
	for idx := range want {
		if repo.calls[idx] != want[idx] {
			t.Fatalf("calls = %v, want %v", repo.calls, want)
		}
	}
}

func TestRecalculateScoresRefreshesPartialPassWithoutCompletingGeneration(t *testing.T) {
	repo := &recalculationRepositoryStub{scoreErr: model.ErrRecalculationPending}
	service := NewService(repo, config.ConfigSuspiciousContracts{})
	if err := service.RecalculateScores(t.Context()); err != nil {
		t.Fatal(err)
	}
	want := []string{"capture", "scores", "cleanup", "refresh"}
	if len(repo.calls) != len(want) {
		t.Fatalf("calls = %v, want %v", repo.calls, want)
	}
	for idx := range want {
		if repo.calls[idx] != want[idx] {
			t.Fatalf("calls = %v, want %v", repo.calls, want)
		}
	}
}

type recalculationRepositoryStub struct {
	Repository
	calls       []string
	cleanupDays int
	scoreErr    error
}

func (s *recalculationRepositoryStub) CaptureRecalculationGeneration(context.Context) (int64, error) {
	s.calls = append(s.calls, "capture")
	return 17, nil
}

func (s *recalculationRepositoryStub) CompleteRecalculationGeneration(
	_ context.Context,
	generation int64,
) error {
	if generation != 17 {
		panic("unexpected generation")
	}
	s.calls = append(s.calls, "complete")
	return nil
}

func (s *recalculationRepositoryStub) RecalculateScores(context.Context, config.ConfigSuspiciousContracts) error {
	s.calls = append(s.calls, "scores")
	return s.scoreErr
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
