package rnu

import (
	"context"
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
