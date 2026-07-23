package admin

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPublicationObjectIDIsStableAndDoesNotExposeStorageCoordinates(t *testing.T) {
	objectID := publicationObjectID("private-export-bucket", "e2e/run-id/unloads/report.xlsx")

	require.Equal(t, "7d94a93d9aa051743fb1120dc1dad797", objectID)
	require.NotContains(t, objectID, "private-export-bucket")
	require.NotContains(t, objectID, "report.xlsx")
}
