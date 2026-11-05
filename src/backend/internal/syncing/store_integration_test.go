package syncing

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
)

// TestArchivalProgressOnPostgres runs the archival progress queries against a
// database with every migration applied.
func TestArchivalProgressOnPostgres(t *testing.T) {
	dsn := os.Getenv("ADALQARAU_SYNC_PIPELINE_INTEGRATION_DSN")
	if dsn == "" {
		t.Skip("ADALQARAU_SYNC_PIPELINE_INTEGRATION_DSN is not set")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()
	_, err = pool.Exec(ctx, "TRUNCATE archival_contract_sync_progress")
	require.NoError(t, err)
	store := NewStore(db.New(pool))

	require.NoError(t, store.EnsureArchivalYears(ctx, 2016, 2018))
	require.NoError(t, store.EnsureArchivalYears(ctx, 2017, 2019))
	years, err := store.IncompleteArchivalYears(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int{2016, 2017, 2018, 2019}, years)

	require.NoError(t, store.SaveArchivalCursor(ctx, 2017, 120, 40))
	require.NoError(t, store.SaveArchivalCursor(ctx, 2017, 160, 40))
	cursor, completed, err := store.ArchivalCursor(ctx, 2017)
	require.NoError(t, err)
	assert.Equal(t, int64(160), cursor)
	assert.False(t, completed)

	require.NoError(t, store.CompleteArchivalYear(ctx, 2017))
	// A late page of a completed year moves nothing.
	require.NoError(t, store.SaveArchivalCursor(ctx, 2017, 999, 1))
	cursor, completed, err = store.ArchivalCursor(ctx, 2017)
	require.NoError(t, err)
	assert.Equal(t, int64(160), cursor)
	assert.True(t, completed)

	var synced int64
	require.NoError(t, pool.QueryRow(ctx,
		"SELECT contracts_synced FROM archival_contract_sync_progress WHERE fin_year = 2017").Scan(&synced))
	assert.Equal(t, int64(80), synced)

	years, err = store.IncompleteArchivalYears(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int{2016, 2018, 2019}, years)
}
