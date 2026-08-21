package admin

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPublicationObjectIDIsStableAndDoesNotExposeStorageCoordinates(t *testing.T) {
	objectID := publicationObjectID("private-export-bucket", "exports/run-id/unloads/report.xlsx")

	require.Equal(t, "1e8a514914a92de42b15aa432d2a8b5b", objectID)
	require.NotContains(t, objectID, "private-export-bucket")
	require.NotContains(t, objectID, "report.xlsx")
}
