package unloadexcel_test

import (
	"testing"

	unload_excel "github.com/QaraLabs/adalqarau/src/backend/internal/service/unload_excel"
	"github.com/stretchr/testify/require"
)

func TestNewServiceRejectsMissingDependencies(t *testing.T) {
	t.Parallel()

	service, err := unload_excel.NewService(unload_excel.ServiceDependencies{})
	require.Nil(t, service)
	require.ErrorContains(t, err, "repository is required")
}

func TestNewWorkerRejectsIncompleteRuntimeGraph(t *testing.T) {
	t.Parallel()

	worker, err := unload_excel.NewWorker(unload_excel.WorkerDependencies{})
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
