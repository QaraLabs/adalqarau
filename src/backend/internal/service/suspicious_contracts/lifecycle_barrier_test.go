package suspiciouscontracts

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

func TestRecalculateScoresHoldsLifecycleBarrierAcrossFullPipeline(t *testing.T) {
	events := []string{}
	barrier := &lifecycleBarrierStub{events: &events}
	repo := &barrierRepositoryStub{events: &events}
	service := NewService(repo, config.ConfigSuspiciousContracts{}).
		WithE2ELifecycleBarrier(barrier)

	if err := service.RecalculateScores(t.Context()); err != nil {
		t.Fatalf("RecalculateScores() error = %v", err)
	}
	want := []string{
		"acquire", "capture", "weights", "scores", "cleanup", "refresh", "complete", "release",
	}
	assertEvents(t, events, want)
}

func TestFinalVerdictAcquiresBarrierBeforeMutation(t *testing.T) {
	events := []string{}
	barrier := &lifecycleBarrierStub{events: &events}
	repo := &barrierRepositoryStub{events: &events}
	service := NewService(repo, config.ConfigSuspiciousContracts{}).
		WithE2ELifecycleBarrier(barrier)

	_, err := service.SetContractVerdict(t.Context(), model.ContractVerdictUpdate{
		ContractID: 7,
		Verdict:    model.ContractVerdictDone,
	}, nil)
	if err != nil {
		t.Fatalf("SetContractVerdict() error = %v", err)
	}
	want := []string{"get", "acquire", "set", "weights", "get", "release"}
	assertEvents(t, events, want)
}

func TestFinalVerdictBarrierFailureDoesNotWriteOrLearn(t *testing.T) {
	events := []string{}
	barrierErr := errors.New("lifecycle busy")
	barrier := &lifecycleBarrierStub{events: &events, acquireErr: barrierErr}
	repo := &barrierRepositoryStub{events: &events}
	service := NewService(repo, config.ConfigSuspiciousContracts{}).
		WithE2ELifecycleBarrier(barrier)

	_, err := service.SetContractVerdict(t.Context(), model.ContractVerdictUpdate{
		ContractID: 7,
		Verdict:    model.ContractVerdictDone,
	}, nil)
	if !errors.Is(err, barrierErr) {
		t.Fatalf("SetContractVerdict() error = %v, want %v", err, barrierErr)
	}
	assertEvents(t, events, []string{"get", "acquire"})
}

func assertEvents(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("events = %v, want %v", got, want)
		}
	}
}

type lifecycleBarrierStub struct {
	events     *[]string
	acquireErr error
}

func (s *lifecycleBarrierStub) AcquireExclusive(context.Context) (func() error, error) {
	*s.events = append(*s.events, "acquire")
	if s.acquireErr != nil {
		return nil, s.acquireErr
	}
	return func() error {
		*s.events = append(*s.events, "release")
		return nil
	}, nil
}

type barrierRepositoryStub struct {
	Repository
	events *[]string
}

func (s *barrierRepositoryStub) CaptureRecalculationGeneration(context.Context) (int64, error) {
	*s.events = append(*s.events, "capture")
	return 1, nil
}

func (s *barrierRepositoryStub) CompleteRecalculationGeneration(context.Context, int64) error {
	*s.events = append(*s.events, "complete")
	return nil
}

func (s *barrierRepositoryStub) RecalculateWeights(
	context.Context,
	config.ConfigSuspiciousContracts,
) error {
	*s.events = append(*s.events, "weights")
	return nil
}

func (s *barrierRepositoryStub) RecalculateScores(
	context.Context,
	config.ConfigSuspiciousContracts,
) error {
	*s.events = append(*s.events, "scores")
	return nil
}

func (s *barrierRepositoryStub) CleanupHistory(context.Context, int) error {
	*s.events = append(*s.events, "cleanup")
	return nil
}

func (s *barrierRepositoryStub) RefreshCompanyRiskView(context.Context) error {
	*s.events = append(*s.events, "refresh")
	return nil
}

func (s *barrierRepositoryStub) EnsureContractAccess(
	context.Context,
	int64,
	[]int64,
) error {
	*s.events = append(*s.events, "get")
	return nil
}

func (s *barrierRepositoryStub) GetContractByID(
	context.Context,
	int64,
	[]int64,
) (*model.Contract, error) {
	*s.events = append(*s.events, "get")
	return &model.Contract{}, nil
}

func (s *barrierRepositoryStub) SetContractVerdict(
	context.Context,
	model.ContractVerdictUpdate,
) error {
	*s.events = append(*s.events, "set")
	return nil
}
