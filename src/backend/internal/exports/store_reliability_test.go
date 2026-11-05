package exports

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

// reliabilityQueriesStub records what Store passes to the queries a test is
// about; any other query panics on the nil Queries it embeds.
type reliabilityQueriesStub struct {
	Queries
	claimParams           db.ClaimUnloadRequestParams
	claimRow              db.ClaimUnloadRequestRow
	completeParams        db.CompleteUnloadParams
	completeErr           error
	publicationLockParams db.CheckUnloadLeaseParams
	publicationLockErr    error
	events                *[]string
}

func (q *reliabilityQueriesStub) ClaimUnloadRequest(_ context.Context, arg db.ClaimUnloadRequestParams) (db.ClaimUnloadRequestRow, error) {
	q.claimParams = arg
	row := q.claimRow
	row.Request = []byte(`{}`)
	return row, nil
}

func (q *reliabilityQueriesStub) CheckUnloadLease(_ context.Context, arg db.CheckUnloadLeaseParams) (int64, error) {
	q.publicationLockParams = arg
	if q.events != nil {
		*q.events = append(*q.events, "lock")
	}
	if q.publicationLockErr != nil {
		return 0, q.publicationLockErr
	}
	return int64(arg.ID), nil
}

func (q *reliabilityQueriesStub) CompleteUnload(_ context.Context, arg db.CompleteUnloadParams) (int32, error) {
	q.completeParams = arg
	if q.events != nil {
		*q.events = append(*q.events, "complete")
	}
	if q.completeErr != nil {
		return 0, q.completeErr
	}
	return int32(export.UnloadStatusCompleted), nil
}

func TestPublishUnloadChecksTheLeaseAroundTheCopy(t *testing.T) {
	events := []string{}
	queries := &reliabilityQueriesStub{events: &events}
	repo := NewStore(nil, queries, nil)

	changed, err := repo.PublishUnload(
		t.Context(), 42, "exports", "report.xlsx", "lease",
		func(context.Context) error {
			events = append(events, "copy")
			return nil
		},
	)
	require.NoError(t, err)
	require.True(t, changed)
	require.Equal(t, []string{"lock", "copy", "complete"}, events)
	require.Equal(t, int32(42), queries.publicationLockParams.ID)
	require.Equal(t, "lease", queries.publicationLockParams.LeaseToken)
	require.Equal(t, "lease", queries.completeParams.LeaseToken, "a fenced attempt cannot complete")
}

func TestPublishUnloadDoesNotCopyAfterLeaseLoss(t *testing.T) {
	events := []string{}
	queries := &reliabilityQueriesStub{events: &events, publicationLockErr: pgx.ErrNoRows}
	repo := NewStore(nil, queries, nil)

	changed, err := repo.PublishUnload(
		t.Context(), 42, "exports", "report.xlsx", "stale-lease",
		func(context.Context) error {
			t.Fatal("stale lease published object")
			return nil
		},
	)
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, []string{"lock"}, events)
}

func TestPublishUnloadReportsALeaseLostDuringTheCopy(t *testing.T) {
	events := []string{}
	queries := &reliabilityQueriesStub{events: &events, completeErr: pgx.ErrNoRows}
	repo := NewStore(nil, queries, nil)

	changed, err := repo.PublishUnload(
		t.Context(), 42, "exports", "report.xlsx", "lease",
		func(context.Context) error { return nil },
	)
	require.NoError(t, err)
	require.False(t, changed)
}

func TestPublishUnloadLeavesCopiedObjectForReconciliationWhenCompleteFails(t *testing.T) {
	events := []string{}
	queries := &reliabilityQueriesStub{events: &events, completeErr: errors.New("injected complete failure")}
	repo := NewStore(nil, queries, nil)

	changed, err := repo.PublishUnload(
		t.Context(), 42, "exports", "report.xlsx", "lease",
		func(context.Context) error {
			events = append(events, "copy")
			return nil
		},
	)
	require.ErrorContains(t, err, "injected complete failure")
	require.False(t, changed)
	require.Equal(t, []string{"lock", "copy", "complete"}, events)
}

func TestRepositoryClaimsUseUniqueLeaseTokens(t *testing.T) {
	queries := &reliabilityQueriesStub{}
	repo := NewStore(nil, queries, nil)

	first, err := repo.ClaimUnload(t.Context(), 42)
	require.NoError(t, err)
	require.Equal(t, int32(42), queries.claimParams.ID)
	require.Equal(t, int32(export.UnloadStatusCreated), queries.claimParams.StatusCreated)
	require.Equal(t, int32(export.UnloadStatusInProgress), queries.claimParams.StatusInProgress)
	second, err := repo.ClaimUnload(t.Context(), 42)
	require.NoError(t, err)

	require.NotEmpty(t, first.Unload.LeaseToken)
	require.NotEqual(t, first.Unload.LeaseToken, second.Unload.LeaseToken)
	require.Equal(t, second.Unload.LeaseToken, queries.claimParams.LeaseToken)
	require.Nil(t, second.LeftoverStaging)
	require.Nil(t, second.LeftoverPublication)
}

func TestRepositoryClaimReturnsAnEarlierAttemptsObjects(t *testing.T) {
	text := func(value string) *string { return &value }
	queries := &reliabilityQueriesStub{claimRow: db.ClaimUnloadRequestRow{
		ID: 42, Status: int32(export.UnloadStatusInProgress),
		StagingBucket: text("exports"), StagingKey: text(".staging/report"), StagingLeaseToken: text("earlier"),
		PublicationBucket: text("exports"), PublicationKey: text("unloads/report.xlsx"),
		PublicationToken: text("publication"), PublicationLeaseToken: text("earlier"), PublicationCleanupAttempts: 2,
	}}
	repo := NewStore(nil, queries, nil)

	attempt, err := repo.ClaimUnload(t.Context(), 42)

	require.NoError(t, err)
	require.Equal(t, &export.UnloadStagingCleanup{
		UnloadID: 42, Bucket: "exports", Key: ".staging/report", LeaseToken: "earlier",
	}, attempt.LeftoverStaging)
	require.Equal(t, &export.UnloadPublicationCleanup{
		UnloadID: 42, Status: export.UnloadStatusInProgress, Bucket: "exports", Key: "unloads/report.xlsx",
		PublicationToken: "publication", Attempts: 2,
	}, attempt.LeftoverPublication)
}

func TestBoundUnloadDiagnosticPreservesUTF8(t *testing.T) {
	diagnostic := "абв" + "🙂"
	bound := boundUnloadDiagnostic(diagnostic)
	require.Equal(t, diagnostic, bound)

	longDiagnostic := "x" + strings.Repeat("🙂", maxUnloadDiagnosticLength/4+1)
	bound = boundUnloadDiagnostic(longDiagnostic)
	require.True(t, len(bound) <= maxUnloadDiagnosticLength)
	require.True(t, utf8.ValidString(bound))
}
