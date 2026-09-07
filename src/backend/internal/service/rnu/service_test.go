package rnu

import (
	"context"
	"strconv"
	"testing"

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
	replaced bool
}

func (r *repositoryStub) Count(context.Context) (int64, error) { return r.count, nil }
func (r *repositoryStub) ReplaceAll(context.Context, []rnumodel.Entry) (int64, error) {
	r.replaced = true
	return 0, nil
}
func (*repositoryStub) ListCompany(context.Context, string, []int32, bool) ([]rnumodel.Entry, error) {
	return nil, nil
}

func TestSyncRejectsSuspiciouslyIncompleteSnapshot(t *testing.T) {
	repo := &repositoryStub{count: 10}
	entries := []rnumodel.Entry{{SourceEntryID: "1"}, {SourceEntryID: "2"}, {SourceEntryID: "3"}, {SourceEntryID: "4"}}

	_, _, err := NewService(repo).Sync(context.Background(), sourceStub{entries: entries})

	require.ErrorContains(t, err, "refusing destructive reconciliation")
	require.False(t, repo.replaced)
}

func TestSyncRejectsEmptySnapshot(t *testing.T) {
	repo := &repositoryStub{count: 10}

	_, _, err := NewService(repo).Sync(context.Background(), sourceStub{})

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
			count, _, err := NewService(repo).Sync(t.Context(), source)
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
