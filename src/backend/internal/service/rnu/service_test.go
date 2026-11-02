package rnu

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	rnumodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
	"github.com/stretchr/testify/require"
)

type sourceStub struct {
	entries []rnumodel.Entry
}

func (s sourceStub) FetchRNUPage(context.Context, int64, int) ([]rnumodel.Entry, int64, bool, error) {
	return s.entries, 1, false, nil
}

type repositoryStub struct {
	count    int64
	countErr error
	replaced bool
}

func (r *repositoryStub) Count(context.Context) (int64, error) { return r.count, r.countErr }
func (r *repositoryStub) ReplaceAll(context.Context, []rnumodel.Entry) error {
	r.replaced = true
	return nil
}
func (*repositoryStub) ListCompany(context.Context, string, []int32, bool) ([]rnumodel.Entry, error) {
	return nil, nil
}

type markerStub struct{ marks int }

func (m *markerStub) BumpIngestionGeneration(context.Context) error {
	m.marks++
	return nil
}

func TestSyncMarksIngestionAroundTheReplacement(t *testing.T) {
	repo := &repositoryStub{}
	marker := &markerStub{}

	count, err := NewService(repo, marker).Sync(context.Background(), sourceStub{entries: []rnumodel.Entry{{SourceEntryID: "1"}}})

	require.NoError(t, err)
	require.Equal(t, 1, count)
	require.True(t, repo.replaced)
	require.Equal(t, 2, marker.marks)
}

func TestSyncRejectsSuspiciouslyIncompleteSnapshot(t *testing.T) {
	repo := &repositoryStub{count: 10}
	entries := []rnumodel.Entry{{SourceEntryID: "1"}, {SourceEntryID: "2"}, {SourceEntryID: "3"}, {SourceEntryID: "4"}}

	_, err := NewService(repo, &markerStub{}).Sync(context.Background(), sourceStub{entries: entries})

	require.ErrorContains(t, err, "refusing destructive reconciliation")
	require.False(t, repo.replaced)
}

func TestSyncStoresTheRegisterBeforeTheFirstBuild(t *testing.T) {
	repo := &repositoryStub{countErr: fmt.Errorf("count: %w", apperror.ErrAnalyticsNotBuilt)}

	count, err := NewService(repo, &markerStub{}).Sync(context.Background(), sourceStub{entries: []rnumodel.Entry{{SourceEntryID: "1"}}})

	require.NoError(t, err)
	require.Equal(t, 1, count)
	require.True(t, repo.replaced, "the first build must find the register")
}

func TestSyncFailsWhenTheRegisterCannotBeRead(t *testing.T) {
	repo := &repositoryStub{countErr: errors.New("analytics is unavailable")}

	_, err := NewService(repo, &markerStub{}).Sync(context.Background(), sourceStub{entries: []rnumodel.Entry{{SourceEntryID: "1"}}})

	require.Error(t, err, "the size guard must not be skipped for an ordinary failure")
	require.False(t, repo.replaced)
}

func TestSyncRejectsEmptySnapshot(t *testing.T) {
	repo := &repositoryStub{count: 10}

	_, err := NewService(repo, &markerStub{}).Sync(context.Background(), sourceStub{})

	require.ErrorContains(t, err, "contained no public")
	require.False(t, repo.replaced)
}

type paginatedSourceStub struct {
	nexts  []int64
	afters []int64
}

func (s *paginatedSourceStub) FetchRNUPage(_ context.Context, after int64, _ int) ([]rnumodel.Entry, int64, bool, error) {
	i := len(s.afters)
	s.afters = append(s.afters, after)
	if i >= len(s.nexts) {
		return nil, after, false, nil
	}
	return []rnumodel.Entry{{SourceEntryID: strconv.FormatInt(s.nexts[i], 10)}}, s.nexts[i], true, nil
}

func TestSyncPagination(t *testing.T) {
	for _, tc := range []struct {
		name      string
		nexts     []int64
		wantError bool
	}{
		{name: "descending", nexts: []int64{17253, 17053, 16853}},
		{name: "ascending", nexts: []int64{1, 2, 3}},
		{name: "repeated", nexts: []int64{17253, 17253}, wantError: true},
		{name: "cycle", nexts: []int64{17253, 17053, 17253}, wantError: true},
		{name: "invalid", nexts: []int64{17253, -1}, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &repositoryStub{}
			source := &paginatedSourceStub{nexts: tc.nexts}
			count, err := NewService(repo, &markerStub{}).Sync(t.Context(), source)
			if tc.wantError {
				require.ErrorContains(t, err, "cursor did not advance")
				require.False(t, repo.replaced)
				return
			}
			require.NoError(t, err)
			require.True(t, repo.replaced)
			require.Equal(t, len(tc.nexts), count)
			require.Equal(t, append([]int64{0}, tc.nexts...), source.afters)
		})
	}
}
