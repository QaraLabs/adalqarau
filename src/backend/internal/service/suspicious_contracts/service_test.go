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
	want := []string{"capture", "weights", "scores", "cleanup", "refresh", "complete"}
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
	want := []string{"capture", "weights", "scores"}
	if len(repo.calls) != len(want) {
		t.Fatalf("calls = %v, want %v", repo.calls, want)
	}
	for idx := range want {
		if repo.calls[idx] != want[idx] {
			t.Fatalf("calls = %v, want %v", repo.calls, want)
		}
	}
}

func TestSetContractVerdictRecalculatesWeightsBeforeHydratingTerminalVerdict(t *testing.T) {
	repo := &hotPathRepositoryStub{}
	service := NewService(repo, config.ConfigSuspiciousContracts{})
	update := model.ContractVerdictUpdate{
		ContractID: 42,
		Verdict:    model.ContractVerdictDone,
	}

	contract, err := service.SetContractVerdict(t.Context(), update, []int64{7})
	if err != nil {
		t.Fatalf("set contract verdict: %v", err)
	}
	if contract.ContractID != update.ContractID {
		t.Fatalf("contract ID = %d, want %d", contract.ContractID, update.ContractID)
	}
	want := []string{"access", "set", "weights", "hydrate"}
	if len(repo.calls) != len(want) {
		t.Fatalf("calls = %v, want %v", repo.calls, want)
	}
	for idx := range want {
		if repo.calls[idx] != want[idx] {
			t.Fatalf("calls = %v, want %v", repo.calls, want)
		}
	}
}

func TestSetContractVerdictSynchronouslyRecalculatesScoresWhenEnabled(t *testing.T) {
	t.Setenv("SUSPICIOUS_CONTRACTS_SYNC_SCORE_RECALC_AFTER_VERDICT", "1")
	repo := &hotPathRepositoryStub{}
	service := NewService(repo, config.ConfigSuspiciousContracts{})
	update := model.ContractVerdictUpdate{
		ContractID: 42,
		Verdict:    model.ContractVerdictDone,
	}

	if _, err := service.SetContractVerdict(t.Context(), update, []int64{7}); err != nil {
		t.Fatalf("set contract verdict: %v", err)
	}
	want := []string{"access", "set", "weights", "scores", "hydrate"}
	if len(repo.calls) != len(want) {
		t.Fatalf("calls = %v, want %v", repo.calls, want)
	}
	for idx := range want {
		if repo.calls[idx] != want[idx] {
			t.Fatalf("calls = %v, want %v", repo.calls, want)
		}
	}
}

func TestResetIndicatorWeightDefersScoreRecalculation(t *testing.T) {
	repo := &hotPathRepositoryStub{}
	service := NewService(repo, config.ConfigSuspiciousContracts{})

	item, err := service.ResetIndicatorWeight(t.Context(), "joint_bidders")
	if err != nil {
		t.Fatalf("reset indicator weight: %v", err)
	}
	if item.IndicatorID != "joint_bidders" {
		t.Fatalf("indicator ID = %q, want joint_bidders", item.IndicatorID)
	}
	if len(repo.calls) != 1 || repo.calls[0] != "reset" {
		t.Fatalf("calls = %v, want [reset]", repo.calls)
	}
}

type recalculationRepositoryStub struct {
	Repository
	calls       []string
	cleanupDays int
	scoreErr    error
}

type hotPathRepositoryStub struct {
	Repository
	calls []string
}

func (s *hotPathRepositoryStub) EnsureContractAccess(
	context.Context,
	int64,
	[]int64,
) error {
	s.calls = append(s.calls, "access")
	return nil
}

func (s *hotPathRepositoryStub) SetContractVerdict(
	context.Context,
	model.ContractVerdictUpdate,
) error {
	s.calls = append(s.calls, "set")
	return nil
}

func (s *hotPathRepositoryStub) GetContractByID(
	_ context.Context,
	contractID int64,
	_ []int64,
) (*model.Contract, error) {
	s.calls = append(s.calls, "hydrate")
	return &model.Contract{ContractID: contractID}, nil
}

func (s *hotPathRepositoryStub) ResetIndicatorWeight(
	_ context.Context,
	indicatorID string,
	_ config.ConfigSuspiciousContracts,
) (*model.IndicatorWeightInfo, error) {
	s.calls = append(s.calls, "reset")
	return &model.IndicatorWeightInfo{IndicatorID: indicatorID}, nil
}

func (s *hotPathRepositoryStub) RecalculateWeights(
	context.Context,
	config.ConfigSuspiciousContracts,
) error {
	s.calls = append(s.calls, "weights")
	return nil
}

func (s *hotPathRepositoryStub) RecalculateScores(
	context.Context,
	config.ConfigSuspiciousContracts,
) error {
	s.calls = append(s.calls, "scores")
	return nil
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

func (s *recalculationRepositoryStub) RecalculateWeights(context.Context, config.ConfigSuspiciousContracts) error {
	s.calls = append(s.calls, "weights")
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
