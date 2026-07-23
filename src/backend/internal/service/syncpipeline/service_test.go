package syncpipeline

import (
	"context"
	"errors"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	contractservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/contract"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSyncQueryBoundaryPopulatesStatusLeaseAndRetryParameters(t *testing.T) {
	t.Parallel()

	stub := &syncQueryDBStub{}
	svc := &Service{queries: db.New(stub)}
	ctx := t.Context()

	if err := svc.ensureArchivalContractSyncTasks(ctx, 2020, 2022); err != nil {
		t.Fatal(err)
	}
	if err := svc.checkpointArchivalContractSyncTask(ctx, 7, "lease-a", 11, 3); err != nil {
		t.Fatal(err)
	}
	if err := svc.failArchivalContractSyncTask(ctx, 7, "lease-b", errors.New("failed")); err != nil {
		t.Fatal(err)
	}
	if err := svc.checkpointChunk(ctx, 8, "lease-c", 12, 4); err != nil {
		t.Fatal(err)
	}
	if err := svc.failTenderJob(ctx, 9, "lease-d", errors.New("failed")); err != nil {
		t.Fatal(err)
	}

	if got := stub.execCalls[0].args[0]; got != statusPending {
		t.Fatalf("ensure pending status = %v, want %q", got, statusPending)
	}
	if got := stub.execCalls[1].args[2]; got != int32(defaultLease.Seconds()) {
		t.Fatalf("archival checkpoint lease = %v, want %v", got, defaultLease.Seconds())
	}
	if got := stringArg(stub.execCalls[1].args[5]); got != "lease-a" {
		t.Fatalf("archival checkpoint lease owner = %v, want lease-a", got)
	}
	if got := stub.execCalls[2].args[1]; got != int32(defaultRetryDelay.Seconds()) {
		t.Fatalf("archival retry delay = %v, want %v", got, defaultRetryDelay.Seconds())
	}
	if got := stringArg(stub.execCalls[2].args[5]); got != "lease-b" {
		t.Fatalf("archival failure lease owner = %v, want lease-b", got)
	}
	if got := stub.execCalls[3].args[2]; got != int32(defaultLease.Seconds()) {
		t.Fatalf("chunk lease = %v, want %v", got, defaultLease.Seconds())
	}
	if got := stringArg(stub.execCalls[3].args[5]); got != "lease-c" {
		t.Fatalf("chunk checkpoint lease owner = %v, want lease-c", got)
	}
	if got := stub.execCalls[4].args[1]; got != int32(defaultRetryDelay.Seconds()) {
		t.Fatalf("tender retry delay = %v, want %v", got, defaultRetryDelay.Seconds())
	}
	if got := stringArg(stub.execCalls[4].args[5]); got != "lease-d" {
		t.Fatalf("tender failure lease owner = %v, want lease-d", got)
	}
}

func stringArg(value interface{}) string {
	if pointer, ok := value.(*string); ok && pointer != nil {
		return *pointer
	}
	valueString, _ := value.(string)
	return valueString
}

func TestLeaseUpdatesRejectStaleOwner(t *testing.T) {
	t.Parallel()

	stub := &syncQueryDBStub{forceZeroRows: true}
	svc := &Service{queries: db.New(stub)}
	if err := svc.completeTenderJob(t.Context(), 9, "stale-lease"); !errors.Is(err, errLeaseLost) {
		t.Fatalf("complete stale tender lease error = %v, want %v", err, errLeaseLost)
	}
}

func TestNewLeaseOwnerIsUniqueAndRetainsWorkerIdentity(t *testing.T) {
	t.Parallel()

	first := newLeaseOwner("worker-1")
	second := newLeaseOwner("worker-1")
	if first == second {
		t.Fatal("claim-scoped lease owners must be unique")
	}
	for _, owner := range []string{first, second} {
		if len(owner) <= len("worker-1:") || owner[:len("worker-1:")] != "worker-1:" {
			t.Fatalf("lease owner %q does not retain worker identity", owner)
		}
	}
}

func TestProcessArchivalContractTaskPagesStopsAfterLimit(t *testing.T) {
	t.Parallel()

	callCount := 0
	fetch := func(_ context.Context, _ config.Config, _ int, cursorAfter int64) (contractservice.SyncPageResult, error) {
		callCount++
		if cursorAfter == 0 {
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{123, 456},
			}, nil
		}

		return contractservice.SyncPageResult{
			Done:       false,
			NextCursor: 22,
			Synced:     3,
			TrdBuyIDs:  []int64{789},
		}, nil
	}

	checkpointCalls := 0
	checkpoint := func(_ context.Context, _ int64, _ int64, _ int) error {
		checkpointCalls++
		return nil
	}

	_, err := processArchivalContractTaskPages(
		context.Background(),
		config.Config{},
		archivalTask{ID: 1, FinYear: 2020},
		1,
		fetch,
		func(_ context.Context, _ []int64) error { return nil },
		checkpoint,
		func(_ context.Context, _ int64) error { return nil },
		func(_ context.Context, _ int64) error { return nil },
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 1 {
		t.Fatalf("expected 1 fetch call, got %d", callCount)
	}
	if checkpointCalls != 1 {
		t.Fatalf("expected 1 checkpoint call, got %d", checkpointCalls)
	}
}

func TestProcessArchivalContractTaskPagesKeepsTaskClaimableAfterPartialBatch(t *testing.T) {
	t.Parallel()

	callCount := 0
	fetch := func(_ context.Context, _ config.Config, _ int, cursorAfter int64) (contractservice.SyncPageResult, error) {
		callCount++
		switch callCount {
		case 1:
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: cursorAfter + 10,
				Synced:     2,
				TrdBuyIDs:  []int64{1},
			}, nil
		case 2:
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: cursorAfter + 20,
				Synced:     3,
				TrdBuyIDs:  []int64{2},
			}, nil
		default:
			t.Fatalf("unexpected fetch call %d", callCount)
			return contractservice.SyncPageResult{}, nil
		}
	}

	checkpointCalls := 0
	releaseCalls := 0
	completeCalls := 0
	pages, err := processArchivalContractTaskPages(
		context.Background(),
		config.Config{},
		archivalTask{ID: 4, FinYear: 2023},
		2,
		fetch,
		func(_ context.Context, _ []int64) error { return nil },
		func(_ context.Context, _ int64, _ int64, _ int) error {
			checkpointCalls++
			return nil
		},
		func(_ context.Context, _ int64) error {
			releaseCalls++
			return nil
		},
		func(_ context.Context, _ int64) error {
			completeCalls++
			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pages != 2 {
		t.Fatalf("expected 2 pages processed, got %d", pages)
	}
	if callCount != 2 {
		t.Fatalf("expected 2 fetch calls, got %d", callCount)
	}
	if checkpointCalls != 2 {
		t.Fatalf("expected checkpoint on each processed page, got %d", checkpointCalls)
	}
	if releaseCalls != 1 {
		t.Fatalf("expected one release after the bounded page batch, got %d", releaseCalls)
	}
	if completeCalls != 0 {
		t.Fatalf(
			"expected no complete calls when task continues in next batch, got %d",
			completeCalls,
		)
	}
}

func TestProcessArchivalContractTaskPagesReturnsDoneTaskWhenLimitExceeded(t *testing.T) {
	t.Parallel()

	completeCalls := 0
	enqueueCalls := 0
	callCount := 0
	fetch := func(_ context.Context, _ config.Config, _ int, _ int64) (contractservice.SyncPageResult, error) {
		callCount++
		if callCount == 1 {
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{123},
			}, nil
		}
		return contractservice.SyncPageResult{
			Done:      true,
			Synced:    3,
			TrdBuyIDs: []int64{456},
		}, nil
	}

	pages, err := processArchivalContractTaskPages(
		context.Background(),
		config.Config{},
		archivalTask{ID: 2, FinYear: 2021, CursorAfter: 5},
		2,
		fetch,
		func(_ context.Context, ids []int64) error {
			enqueueCalls++
			if len(ids) != 0 && ids[0] == 123 {
				return nil
			}
			return nil
		},
		func(_ context.Context, _ int64, _ int64, _ int) error { return nil },
		func(_ context.Context, _ int64) error { return nil },
		func(_ context.Context, _ int64) error {
			completeCalls++
			return nil
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pages != 2 {
		t.Fatalf("expected 2 pages processed, got %d", pages)
	}
	if callCount != 2 {
		t.Fatalf("expected 2 fetch calls, got %d", callCount)
	}
	if enqueueCalls != 1 {
		t.Fatalf("expected 1 enqueue call, got %d", enqueueCalls)
	}
	if completeCalls != 1 {
		t.Fatalf("expected 1 complete call, got %d", completeCalls)
	}
}

func TestProcessArchivalContractTaskPagesReturnsErrorFromFetchAndKeepsProgress(t *testing.T) {
	t.Parallel()

	fetchErr := errors.New("boom")
	callCount := 0
	fetch := func(_ context.Context, _ config.Config, _ int, _ int64) (contractservice.SyncPageResult, error) {
		callCount++
		if callCount == 1 {
			return contractservice.SyncPageResult{
				Done:       false,
				NextCursor: 11,
				Synced:     2,
				TrdBuyIDs:  []int64{1},
			}, nil
		}
		return contractservice.SyncPageResult{}, fetchErr
	}

	checkpointCalls := 0
	_, err := processArchivalContractTaskPages(
		context.Background(),
		config.Config{},
		archivalTask{ID: 3, FinYear: 2022},
		5,
		fetch,
		func(_ context.Context, _ []int64) error { return nil },
		func(_ context.Context, _ int64, _ int64, _ int) error {
			checkpointCalls++
			return nil
		},
		func(_ context.Context, _ int64) error { return nil },
		func(_ context.Context, _ int64) error { return nil },
	)

	if !errors.Is(err, fetchErr) {
		t.Fatalf("expected fetch error, got %v", err)
	}
	if callCount != 2 {
		t.Fatalf("expected 2 fetch calls, got %d", callCount)
	}
	if checkpointCalls != 1 {
		t.Fatalf("expected 1 checkpoint call before failing, got %d", checkpointCalls)
	}
}

type syncExecCall struct {
	args []interface{}
}

type syncQueryDBStub struct {
	execCalls     []syncExecCall
	forceZeroRows bool
}

func (s *syncQueryDBStub) Exec(
	_ context.Context,
	_ string,
	args ...interface{},
) (pgconn.CommandTag, error) {
	s.execCalls = append(s.execCalls, syncExecCall{args: args})
	if s.forceZeroRows {
		return pgconn.NewCommandTag("UPDATE 0"), nil
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (s *syncQueryDBStub) Query(
	context.Context,
	string,
	...interface{},
) (pgx.Rows, error) {
	return nil, errors.New("unexpected query")
}

func (s *syncQueryDBStub) QueryRow(context.Context, string, ...interface{}) pgx.Row {
	return nil
}
