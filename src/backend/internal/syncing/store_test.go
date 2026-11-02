package syncing

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/syncpipeline"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestForEachCalendarChunkUsesNonOverlappingInclusiveDays(t *testing.T) {
	t.Parallel()
	var got [][2]time.Time
	err := forEachCalendarChunk(
		time.Date(2026, 1, 30, 18, 0, 0, 0, time.FixedZone("test", 6*60*60)),
		time.Date(2026, 2, 3, 12, 0, 0, 0, time.UTC),
		2,
		func(from, to time.Time) error {
			got = append(got, [2]time.Time{from, to})
			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := [][2]time.Time{
		{time.Date(2026, 1, 30, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC)},
		{time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC)},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("chunks = %v, want %v", got, want)
	}
}

func TestRepositoryPopulatesLeaseRetryAndStatusParameters(t *testing.T) {
	t.Parallel()
	stub := &queryDBStub{}
	repository := &Store{queries: db.New(stub)}
	ctx := t.Context()

	if err := repository.EnsureArchivalTasks(ctx, 2020, 2022); err != nil {
		t.Fatal(err)
	}
	archival := syncpipeline.ArchivalTask{ID: 7, LeaseOwner: "lease-a"}
	if err := repository.CheckpointArchivalTask(ctx, archival, 11, 3); err != nil {
		t.Fatal(err)
	}
	archival.LeaseOwner = "lease-b"
	if err := repository.FailArchivalTask(ctx, archival, errors.New("failed")); err != nil {
		t.Fatal(err)
	}
	if err := repository.CheckpointChunk(ctx, syncpipeline.Chunk{ID: 8, LeaseOwner: "lease-c"}, 12, 4); err != nil {
		t.Fatal(err)
	}
	if err := repository.FailTenderJob(ctx, syncpipeline.TenderJob{TrdBuyID: 9, LeaseOwner: "lease-d"}, errors.New("failed")); err != nil {
		t.Fatal(err)
	}

	if got := stub.execCalls[0].args[0]; got != statusPending {
		t.Fatalf("ensure pending status = %v, want %q", got, statusPending)
	}
	if got := stub.execCalls[1].args[2]; got != int32(defaultLease.Seconds()) {
		t.Fatalf("archival checkpoint lease = %v, want %v", got, defaultLease.Seconds())
	}
	owner, ok := stub.execCalls[1].args[5].(*string)
	if !ok || owner == nil || *owner != "lease-a" {
		t.Fatalf("archival checkpoint owner = %v, want lease-a", stub.execCalls[1].args[5])
	}
	if got := stub.execCalls[2].args[1]; got != int32(defaultRetry.Seconds()) {
		t.Fatalf("archival retry = %v, want %v", got, defaultRetry.Seconds())
	}
	if got := stub.execCalls[3].args[2]; got != int32(defaultLease.Seconds()) {
		t.Fatalf("chunk checkpoint lease = %v, want %v", got, defaultLease.Seconds())
	}
	if got := stub.execCalls[4].args[2]; got != int32(defaultRetry.Seconds()) {
		t.Fatalf("tender retry = %v, want %v", got, defaultRetry.Seconds())
	}
}

func TestRepositoryRejectsStaleLeaseOwner(t *testing.T) {
	t.Parallel()
	repository := &Store{queries: db.New(&queryDBStub{forceZeroRows: true})}
	err := repository.CompleteTenderJob(t.Context(), syncpipeline.TenderJob{TrdBuyID: 9, LeaseOwner: "stale"})
	if !errors.Is(err, syncpipeline.ErrLeaseLost) {
		t.Fatalf("error = %v, want %v", err, syncpipeline.ErrLeaseLost)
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

func TestIsRetryableUsesWrappedErrorClassification(t *testing.T) {
	t.Parallel()
	if !isRetryable(errors.New("unclassified")) {
		t.Fatal("unclassified errors must remain retryable")
	}
	if isRetryable(fmt.Errorf("fetch: %w", classifiedError(false))) {
		t.Fatal("wrapped permanent error must not be retried")
	}
}

func TestRetryAfterSecondsUsesWrappedClassification(t *testing.T) {
	t.Parallel()
	err := fmt.Errorf("fetch: %w", delayedError{delay: 25 * time.Minute})
	if got := retryAfterSeconds(err); got != 1500 {
		t.Fatalf("retry after seconds = %d, want 1500", got)
	}
}

type classifiedError bool

func (err classifiedError) Error() string   { return "classified" }
func (err classifiedError) Retryable() bool { return bool(err) }

type delayedError struct{ delay time.Duration }

func (err delayedError) Error() string             { return "delayed" }
func (err delayedError) RetryAfter() time.Duration { return err.delay }

type execCall struct{ args []any }

type queryDBStub struct {
	execCalls     []execCall
	forceZeroRows bool
}

func (s *queryDBStub) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	s.execCalls = append(s.execCalls, execCall{args: args})
	if s.forceZeroRows {
		return pgconn.NewCommandTag("UPDATE 0"), nil
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

func (*queryDBStub) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected query")
}

func (*queryDBStub) QueryRow(context.Context, string, ...any) pgx.Row { return nil }
