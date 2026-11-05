package exports_test

import (
	"log/slog"
	"testing"

	s3adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
	"github.com/stretchr/testify/require"
)

func TestNewServiceRejectsMissingDependencies(t *testing.T) {
	t.Parallel()

	service, err := exports.NewService(exports.ServiceDependencies{})
	require.Nil(t, service)
	require.ErrorContains(t, err, "repository is required")
}

func TestNewServiceRequiresAQueue(t *testing.T) {
	t.Parallel()

	service, err := exports.NewService(exports.ServiceDependencies{
		Logger: slog.New(slog.DiscardHandler), Repository: &exports.Store{}, Storage: s3adapter.NewAdapter(nil, "", "bucket"),
	})
	require.Nil(t, service)
	require.ErrorContains(t, err, "queue is required")
}

func TestNewWorkerRejectsIncompleteRuntimeGraph(t *testing.T) {
	t.Parallel()

	worker, err := exports.NewWorker(exports.WorkerDependencies{})
	require.Nil(t, worker)
	for _, dependency := range []string{
		"telegram",
		"workbook renderer",
		"spool budget",
		"all-indicators snapshot opener",
		"individual indicator snapshot opener",
		"all-indicators deadline",
		"secret key",
		"risk indicator source",
		"contract diff source",
		"suspicious contracts source",
	} {
		require.ErrorContains(t, err, dependency)
	}
}

func TestNewWorkerKeepsTimeToPublishAfterTheSnapshotDeadline(t *testing.T) {
	t.Parallel()

	worker, err := exports.NewWorker(exports.WorkerDependencies{AllIndicatorsDeadline: exports.UnloadAttemptTimeout})
	require.Nil(t, worker)
	require.ErrorContains(t, err, "attempt timeout")
}
