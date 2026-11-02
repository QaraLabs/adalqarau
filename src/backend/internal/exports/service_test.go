package exports_test

import (
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
	"github.com/stretchr/testify/require"
)

func TestNewServiceRejectsMissingDependencies(t *testing.T) {
	t.Parallel()

	service, err := exports.NewService(exports.ServiceDependencies{})
	require.Nil(t, service)
	require.ErrorContains(t, err, "repository is required")
}

func TestNewWorkerRejectsIncompleteRuntimeGraph(t *testing.T) {
	t.Parallel()

	worker, err := exports.NewWorker(exports.WorkerDependencies{})
	require.Nil(t, worker)
	for _, dependency := range []string{
		"telegram",
		"worker ID",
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
