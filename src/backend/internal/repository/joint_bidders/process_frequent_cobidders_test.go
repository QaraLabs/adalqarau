package jointbidders

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

type processQueriesStub struct {
	Queries

	start            func(db.StartOrResumeJointBiddersRecalculationParams) (db.StartOrResumeJointBiddersRecalculationRow, error)
	prepare          func(int64) (db.PrepareJointBiddersMembershipSnapshotRow, error)
	preflight        func(int64) (db.PreflightJointBiddersRecalculationRow, error)
	packetGate       func(int64) (db.CheckJointBiddersPacketCapacityRow, error)
	list             func(db.ListIncompleteJointBiddersBatchesParams) ([]db.ListIncompleteJointBiddersBatchesRow, error)
	pair             func(db.ProcessJointBiddersPairBatchParams) (db.ProcessJointBiddersPairBatchRow, error)
	triple           func(db.ProcessJointBiddersTripleBatchParams) (db.ProcessJointBiddersTripleBatchRow, error)
	collusion        func(db.ProcessJointBiddersCollusionParams) (db.ProcessJointBiddersCollusionRow, error)
	publishCollusion func(int64) (int32, error)
	publish          func(int64) (db.PublishJointBiddersRecalculationRow, error)
	cleanup          func() error
	markFail         func(db.MarkJointBiddersRecalculationFailedParams) (bool, error)
}

func (s *processQueriesStub) StartOrResumeJointBiddersRecalculation(
	_ context.Context,
	arg db.StartOrResumeJointBiddersRecalculationParams,
) (db.StartOrResumeJointBiddersRecalculationRow, error) {
	return s.start(arg)
}

func (s *processQueriesStub) PrepareJointBiddersMembershipSnapshot(
	_ context.Context,
	runID int64,
) (db.PrepareJointBiddersMembershipSnapshotRow, error) {
	return s.prepare(runID)
}

func (s *processQueriesStub) PreflightJointBiddersRecalculation(
	_ context.Context,
	runID int64,
) (db.PreflightJointBiddersRecalculationRow, error) {
	return s.preflight(runID)
}

func (s *processQueriesStub) CheckJointBiddersPacketCapacity(
	_ context.Context,
	runID int64,
) (db.CheckJointBiddersPacketCapacityRow, error) {
	return s.packetGate(runID)
}

func (s *processQueriesStub) ListIncompleteJointBiddersBatches(
	_ context.Context,
	arg db.ListIncompleteJointBiddersBatchesParams,
) ([]db.ListIncompleteJointBiddersBatchesRow, error) {
	return s.list(arg)
}

func (s *processQueriesStub) ProcessJointBiddersPairBatch(
	_ context.Context,
	arg db.ProcessJointBiddersPairBatchParams,
) (db.ProcessJointBiddersPairBatchRow, error) {
	return s.pair(arg)
}

func (s *processQueriesStub) ProcessJointBiddersTripleBatch(
	_ context.Context,
	arg db.ProcessJointBiddersTripleBatchParams,
) (db.ProcessJointBiddersTripleBatchRow, error) {
	return s.triple(arg)
}

func (s *processQueriesStub) ProcessJointBiddersCollusion(
	_ context.Context,
	arg db.ProcessJointBiddersCollusionParams,
) (db.ProcessJointBiddersCollusionRow, error) {
	return s.collusion(arg)
}

func (s *processQueriesStub) PublishJointBiddersCollusion(_ context.Context, runID int64) (int32, error) {
	return s.publishCollusion(runID)
}

func (s *processQueriesStub) PublishJointBiddersRecalculation(
	_ context.Context,
	runID int64,
) (db.PublishJointBiddersRecalculationRow, error) {
	return s.publish(runID)
}

func (s *processQueriesStub) CleanupRetainedJointBiddersRecalculations(context.Context) error {
	return s.cleanup()
}

func (s *processQueriesStub) MarkJointBiddersRecalculationFailed(
	_ context.Context,
	arg db.MarkJointBiddersRecalculationFailedParams,
) (bool, error) {
	return s.markFail(arg)
}

func TestProcessFrequentCobiddersMarksRejectedExpectedBatchFailed(t *testing.T) {
	t.Parallel()

	const runID int64 = 89
	queries := readyProcessQueries(t, runID)
	queries.start = func(db.StartOrResumeJointBiddersRecalculationParams) (
		db.StartOrResumeJointBiddersRecalculationRow,
		error,
	) {
		return db.StartOrResumeJointBiddersRecalculationRow{ID: runID, ThroughYear: 2020, ShouldRun: true}, nil
	}
	queries.list = func(db.ListIncompleteJointBiddersBatchesParams) (
		[]db.ListIncompleteJointBiddersBatchesRow,
		error,
	) {
		return []db.ListIncompleteJointBiddersBatchesRow{{Year: 2020, Month: 1}}, nil
	}
	queries.pair = func(db.ProcessJointBiddersPairBatchParams) (db.ProcessJointBiddersPairBatchRow, error) {
		return db.ProcessJointBiddersPairBatchRow{Completed: false}, nil
	}
	failed := false
	queries.markFail = func(arg db.MarkJointBiddersRecalculationFailedParams) (bool, error) {
		failed = arg.RunID == runID && arg.FailureReason != ""
		return failed, nil
	}

	service := NewRepository(queries)
	if _, err := service.Process(t.Context(), time.Time{}); err == nil {
		t.Fatal("rejected expected batch did not fail processing")
	}
	if !failed {
		t.Fatal("rejected expected batch did not mark its run failed")
	}
}

func TestProcessFrequentCobiddersSkipsPublishedGeneration(t *testing.T) {
	t.Parallel()

	queries := &processQueriesStub{
		start: func(db.StartOrResumeJointBiddersRecalculationParams) (db.StartOrResumeJointBiddersRecalculationRow, error) {
			return db.StartOrResumeJointBiddersRecalculationRow{ShouldRun: false}, nil
		},
	}
	service := NewRepository(queries)
	published, err := service.Process(t.Context(), time.Time{})
	if err != nil || published {
		t.Fatalf("published generation rerun = %t, %v", published, err)
	}
}

func TestProcessFrequentCobiddersReturnsPendingAnalyticsWithoutRebuild(t *testing.T) {
	t.Parallel()

	queries := &processQueriesStub{
		start: func(db.StartOrResumeJointBiddersRecalculationParams) (db.StartOrResumeJointBiddersRecalculationRow, error) {
			return db.StartOrResumeJointBiddersRecalculationRow{ShouldRun: false, AnalyticsPending: true}, nil
		},
	}
	service := NewRepository(queries)
	pending, err := service.Process(t.Context(), time.Time{})
	if err != nil || !pending {
		t.Fatalf("pending analytics retry = %t, %v", pending, err)
	}
}

func TestProcessFrequentCobiddersFailsSafelyOnResourceGates(t *testing.T) {
	t.Parallel()

	for index, reason := range []string{
		"ENOSPC free-space capacity fixture",
		"bounded packet estimate exceeds PostgreSQL temp_file_limit gate",
		"bounded packet estimate exceeds PostgreSQL max_wal_size gate",
	} {
		t.Run(reason, func(t *testing.T) {
			runID := int64(109 + index)
			queries := readyProcessQueries(t, runID)
			queries.start = func(db.StartOrResumeJointBiddersRecalculationParams) (db.StartOrResumeJointBiddersRecalculationRow, error) {
				return db.StartOrResumeJointBiddersRecalculationRow{ID: runID, ThroughYear: 2026, ShouldRun: true}, nil
			}
			queries.preflight = func(int64) (db.PreflightJointBiddersRecalculationRow, error) {
				return db.PreflightJointBiddersRecalculationRow{Allowed: false, Reason: reason}, nil
			}
			failed := false
			queries.markFail = func(arg db.MarkJointBiddersRecalculationFailedParams) (bool, error) {
				failed = arg.RunID == runID && arg.FailureReason != ""
				return failed, nil
			}

			service := NewRepository(queries)
			if _, err := service.Process(t.Context(), time.Time{}); err == nil {
				t.Fatal("resource rejection did not fail safely")
			}
			if !failed {
				t.Fatal("resource rejection did not preserve a failed resumable generation")
			}
		})
	}
}

func TestPreflightFrequentCobiddersPreservesFailureStateError(t *testing.T) {
	t.Parallel()

	markErr := errors.New("write failed state")
	queries := &processQueriesStub{
		preflight: func(int64) (db.PreflightJointBiddersRecalculationRow, error) {
			return db.PreflightJointBiddersRecalculationRow{Allowed: false, Reason: "capacity exceeded"}, nil
		},
		markFail: func(db.MarkJointBiddersRecalculationFailedParams) (bool, error) {
			return false, markErr
		},
	}

	_, err := NewRepository(queries).preflightFrequentCobidders(t.Context(), 42)
	if !errors.Is(err, markErr) {
		t.Fatalf("preflight error = %v, want joined mark error", err)
	}
	if !strings.Contains(err.Error(), "capacity exceeded") || !strings.Contains(err.Error(), "recalculation 42") {
		t.Fatalf("preflight error lacks context: %v", err)
	}
}

func TestProcessFrequentCobiddersWindowLeavesGenerationResumable(t *testing.T) {
	t.Parallel()

	const runID int64 = 120
	queries := readyProcessQueries(t, runID)
	queries.start = func(db.StartOrResumeJointBiddersRecalculationParams) (db.StartOrResumeJointBiddersRecalculationRow, error) {
		return db.StartOrResumeJointBiddersRecalculationRow{ID: runID, ThroughYear: 2026, ShouldRun: true}, nil
	}
	prepared := false
	queries.prepare = func(int64) (db.PrepareJointBiddersMembershipSnapshotRow, error) {
		prepared = true
		return db.PrepareJointBiddersMembershipSnapshotRow{}, nil
	}

	service := NewRepository(queries)
	published, err := service.Process(t.Context(), time.Now().Add(-time.Second))
	if err != nil || published {
		t.Fatalf("expired processing window = %t, %v", published, err)
	}
	if prepared {
		t.Fatal("expired processing window started another database transaction")
	}
}

func TestProcessFrequentCobiddersPublishesCollusionEvidenceBeforeRun(t *testing.T) {
	t.Parallel()

	const runID int64 = 122
	queries := readyProcessQueries(t, runID)
	queries.start = func(db.StartOrResumeJointBiddersRecalculationParams) (db.StartOrResumeJointBiddersRecalculationRow, error) {
		return db.StartOrResumeJointBiddersRecalculationRow{ID: runID, ThroughYear: 2026, ShouldRun: true}, nil
	}
	queries.list = func(db.ListIncompleteJointBiddersBatchesParams) ([]db.ListIncompleteJointBiddersBatchesRow, error) {
		return nil, nil
	}
	queries.publish = func(int64) (db.PublishJointBiddersRecalculationRow, error) {
		return db.PublishJointBiddersRecalculationRow{Published: true}, nil
	}
	var calls []string
	queries.collusion = func(arg db.ProcessJointBiddersCollusionParams) (db.ProcessJointBiddersCollusionRow, error) {
		calls = append(calls, fmt.Sprintf("process-%d", arg.ParticipantCount))
		return db.ProcessJointBiddersCollusionRow{Completed: true}, nil
	}
	queries.publishCollusion = func(gotRunID int64) (int32, error) {
		if gotRunID != runID {
			t.Fatalf("collusion publish run ID = %d, want %d", gotRunID, runID)
		}
		calls = append(calls, "publish")
		return 0, nil
	}

	if published, err := NewRepository(queries).Process(t.Context(), time.Time{}); err != nil || !published {
		t.Fatalf("process result = %t, %v", published, err)
	}
	want := []string{"process-2", "process-3", "publish"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("collusion lifecycle calls = %v, want %v", calls, want)
	}
}

func TestProcessFrequentCobiddersCancellationLeavesSnapshotResumable(t *testing.T) {
	t.Parallel()

	const runID int64 = 121
	ctx, cancel := context.WithCancel(t.Context())
	queries := readyProcessQueries(t, runID)
	queries.start = func(db.StartOrResumeJointBiddersRecalculationParams) (db.StartOrResumeJointBiddersRecalculationRow, error) {
		return db.StartOrResumeJointBiddersRecalculationRow{ID: runID, ThroughYear: 2026, ShouldRun: true}, nil
	}
	queries.prepare = func(int64) (db.PrepareJointBiddersMembershipSnapshotRow, error) {
		cancel()
		return db.PrepareJointBiddersMembershipSnapshotRow{Ready: false}, nil
	}
	markedFailed := false
	queries.markFail = func(db.MarkJointBiddersRecalculationFailedParams) (bool, error) {
		markedFailed = true
		return true, nil
	}

	service := NewRepository(queries)
	if _, err := service.Process(ctx, time.Time{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled snapshot error = %v, want context canceled", err)
	}
	if markedFailed {
		t.Fatal("cancellation made the resumable generation terminal")
	}
}

func readyProcessQueries(t *testing.T, runID int64) *processQueriesStub {
	t.Helper()
	return &processQueriesStub{
		collusion: func(db.ProcessJointBiddersCollusionParams) (db.ProcessJointBiddersCollusionRow, error) {
			return db.ProcessJointBiddersCollusionRow{Completed: true}, nil
		},
		publishCollusion: func(int64) (int32, error) { return 0, nil },
		prepare: func(gotRunID int64) (db.PrepareJointBiddersMembershipSnapshotRow, error) {
			if gotRunID != runID {
				t.Fatalf("prepare run ID = %d, want %d", gotRunID, runID)
			}
			return db.PrepareJointBiddersMembershipSnapshotRow{Ready: true, MembershipCount: 12}, nil
		},
		preflight: func(gotRunID int64) (db.PreflightJointBiddersRecalculationRow, error) {
			if gotRunID != runID {
				t.Fatalf("preflight run ID = %d, want %d", gotRunID, runID)
			}
			return db.PreflightJointBiddersRecalculationRow{Allowed: true}, nil
		},
		packetGate: func(gotRunID int64) (db.CheckJointBiddersPacketCapacityRow, error) {
			if gotRunID != runID {
				t.Fatalf("packet gate run ID = %d, want %d", gotRunID, runID)
			}
			return db.CheckJointBiddersPacketCapacityRow{Allowed: true}, nil
		},
		cleanup: func() error { return nil },
		markFail: func(db.MarkJointBiddersRecalculationFailedParams) (bool, error) {
			return true, nil
		},
	}
}
