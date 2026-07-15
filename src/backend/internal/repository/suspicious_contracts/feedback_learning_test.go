package suspiciouscontracts

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	model "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
)

func TestLearningPhaseBoundary(t *testing.T) {
	if got := learningPhase(logisticVerdictThreshold - 1); got != model.IndicatorLearningPhasePrecision {
		t.Fatalf("expected precision below threshold, got %s", got)
	}
	if got := learningPhase(logisticVerdictThreshold); got != model.IndicatorLearningPhaseLogistic {
		t.Fatalf("expected logistic at threshold, got %s", got)
	}
}

func TestBuildWeightUpdateLearningGates(t *testing.T) {
	updatedAt := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	record := indicatorWeightRecord{
		LearnedWeight: 0.5,
		FeedbackCount: minimumFeedbackToLearn,
		Phase:         model.IndicatorLearningPhasePrecision,
	}
	tests := []struct {
		name              string
		agg               feedbackAggregate
		phase             model.IndicatorLearningPhase
		trained           map[string]float64
		expectedCandidate float64
	}{
		{
			name:              "feedback below minimum uses base",
			agg:               feedbackAggregate{Confirmed: 9, FeedbackCount: minimumFeedbackToLearn - 1, DistinctUsers: minimumDistinctUsersToLearn},
			phase:             model.IndicatorLearningPhasePrecision,
			expectedCandidate: 0.5,
		},
		{
			name:              "distinct users below minimum uses base",
			agg:               feedbackAggregate{Confirmed: 10, FeedbackCount: minimumFeedbackToLearn, DistinctUsers: minimumDistinctUsersToLearn - 1},
			phase:             model.IndicatorLearningPhasePrecision,
			expectedCandidate: 0.5,
		},
		{
			name:              "precision phase learns",
			agg:               feedbackAggregate{Confirmed: 10, FeedbackCount: minimumFeedbackToLearn, DistinctUsers: minimumDistinctUsersToLearn},
			phase:             model.IndicatorLearningPhasePrecision,
			expectedCandidate: 0.5 + ((10.0/11.0)-0.5)*learningRate,
		},
		{
			name:              "logistic phase uses trained weight",
			agg:               feedbackAggregate{Confirmed: 10, FeedbackCount: minimumFeedbackToLearn, DistinctUsers: minimumDistinctUsersToLearn},
			phase:             model.IndicatorLearningPhaseLogistic,
			trained:           map[string]float64{"indicator": 1.5},
			expectedCandidate: 1.5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			update := buildWeightUpdate("indicator", 0.5, record, tt.agg, tt.trained, tt.phase, updatedAt)
			expected := blendWeight(0.5, tt.expectedCandidate, tt.agg.FeedbackCount)
			if math.Abs(update.learnedWeight-expected) > weightDiffEpsilon {
				t.Fatalf("expected learned weight %.6f, got %.6f", expected, update.learnedWeight)
			}
			if update.updatedAt != updatedAt {
				t.Fatalf("timestamp changed: expected %v, got %v", updatedAt, update.updatedAt)
			}
		})
	}
}

func TestPersistWeightUpdateMapsTimestampAndHistory(t *testing.T) {
	updatedAt := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	var updateParams db.UpdateSuspiciousIndicatorWeightParams
	var historyParams db.InsertSuspiciousIndicatorWeightHistoryParams
	queries := &weightQueriesStub{
		update: func(_ context.Context, params db.UpdateSuspiciousIndicatorWeightParams) error {
			updateParams = params
			return nil
		},
		history: func(_ context.Context, params db.InsertSuspiciousIndicatorWeightHistoryParams) error {
			historyParams = params
			return nil
		},
	}
	update := weightUpdate{
		indicatorID: "indicator", baseWeight: 0.5, previousLearned: 0.6,
		learnedWeight: 0.7, feedbackCount: 11, precision: 0.8,
		phase: model.IndicatorLearningPhaseLogistic, updatedAt: updatedAt,
		writeHistory: true, historyReason: "reason",
	}
	if err := persistWeightUpdate(context.Background(), queries, update); err != nil {
		t.Fatalf("persist update: %v", err)
	}
	if updateParams.IndicatorID != update.indicatorID || historyParams.IndicatorID != update.indicatorID {
		t.Fatalf("indicator mapping mismatch: update=%+v history=%+v", updateParams, historyParams)
	}
	if updateParams.UpdatedAt.Time != updatedAt || historyParams.CreatedAt.Time != updatedAt {
		t.Fatalf("timestamp not reused: update=%v history=%v", updateParams.UpdatedAt, historyParams.CreatedAt)
	}
}

func TestPersistWeightUpdateStopsAfterUpdateError(t *testing.T) {
	expected := errors.New("update failed")
	historyCalled := false
	queries := &weightQueriesStub{
		update: func(context.Context, db.UpdateSuspiciousIndicatorWeightParams) error { return expected },
		history: func(context.Context, db.InsertSuspiciousIndicatorWeightHistoryParams) error {
			historyCalled = true
			return nil
		},
	}
	err := persistWeightUpdate(context.Background(), queries, weightUpdate{indicatorID: "indicator", writeHistory: true})
	if !errors.Is(err, expected) {
		t.Fatalf("expected update error, got %v", err)
	}
	if historyCalled {
		t.Fatal("history must not be written after update failure")
	}
}

type weightQueriesStub struct {
	Queries
	update  func(context.Context, db.UpdateSuspiciousIndicatorWeightParams) error
	history func(context.Context, db.InsertSuspiciousIndicatorWeightHistoryParams) error
}

func (s *weightQueriesStub) UpdateSuspiciousIndicatorWeight(ctx context.Context, params db.UpdateSuspiciousIndicatorWeightParams) error {
	return s.update(ctx, params)
}

func (s *weightQueriesStub) InsertSuspiciousIndicatorWeightHistory(ctx context.Context, params db.InsertSuspiciousIndicatorWeightHistoryParams) error {
	return s.history(ctx, params)
}

func TestBuildWeightUpdateHistoryDecision(t *testing.T) {
	updatedAt := time.Date(2026, time.July, 15, 12, 0, 0, 0, time.UTC)
	agg := feedbackAggregate{}
	stable := indicatorWeightRecord{
		LearnedWeight: 0.5,
		FeedbackCount: 0,
		Phase:         model.IndicatorLearningPhasePrecision,
	}
	if update := buildWeightUpdate("indicator", 0.5, stable, agg, nil, stable.Phase, updatedAt); update.writeHistory {
		t.Fatalf("stable update should omit history: %+v", update)
	}

	changedCount := stable
	changedCount.FeedbackCount = 1
	if update := buildWeightUpdate("indicator", 0.5, changedCount, agg, nil, stable.Phase, updatedAt); !update.writeHistory {
		t.Fatal("feedback count change should write history")
	}

	changedPhase := stable
	changedPhase.Phase = model.IndicatorLearningPhaseLogistic
	if update := buildWeightUpdate("indicator", 0.5, changedPhase, agg, nil, stable.Phase, updatedAt); !update.writeHistory {
		t.Fatal("phase change should write history")
	}
}
