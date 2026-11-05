package exports

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnloadAuthorizationAndStagingRaceGuardsRemainInSQL(t *testing.T) {
	querySource, err := os.ReadFile("../../queries/unload_excel.sql")
	require.NoError(t, err)
	sql := string(querySource)

	require.Contains(t, sql, "owner_user_id = sqlc.arg('user_id')")
	require.Contains(t, sql, "owner_user_id IS NULL AND author = sqlc.arg('context_login')")
	require.NotContains(t, sql, "WHERE id = sqlc.arg('id');")
	require.GreaterOrEqual(t, strings.Count(sql, "sqlc.arg('all_regions')::boolean"), 4)

	// An attempt records one object of each kind, and reconciliation leaves
	// alone the objects of the attempt that holds the row.
	require.Contains(t, sql, "AND staging_key IS NULL")
	require.Contains(t, sql, "AND publication_key IS NULL")
	require.Contains(t, sql, "AND lease_token IS NOT DISTINCT FROM staging_lease_token")
	require.Contains(t, sql, "AND lease_token IS NOT DISTINCT FROM publication_lease_token")
}
