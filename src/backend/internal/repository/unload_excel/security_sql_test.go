package repository

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnloadAuthorizationAndStagingRaceGuardsRemainInSQL(t *testing.T) {
	querySource, err := os.ReadFile("../../../queries/unload_excel.sql")
	require.NoError(t, err)
	sql := string(querySource)

	require.Contains(t, sql, "owner_user_id = sqlc.arg('user_id')")
	require.Contains(t, sql, "owner_user_id IS NULL AND author = sqlc.arg('context_login')")
	require.NotContains(t, sql, "WHERE id = sqlc.arg('id');")
	require.GreaterOrEqual(t, strings.Count(sql, "sqlc.arg('all_regions')::boolean"), 4)
	require.GreaterOrEqual(t, strings.Count(sql, "sqlc.narg('context_e2e_run_id')"), 8)

	require.Contains(t, sql, "AND ur0.staging_key IS NULL")
	require.Contains(t, sql, "AND ur.staging_key IS NULL")
	require.Contains(t, sql, "AND ur0.locked_by = ur0.staging_worker_id")
	require.Contains(t, sql, "AND ur0.lease_token = ur0.staging_lease_token")
	require.Contains(t, sql, "ur0.locked_at > NOW() - make_interval")
}
