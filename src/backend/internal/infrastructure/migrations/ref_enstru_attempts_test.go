package migrations

import (
	"os"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

// Codes whose prices can never be collected must not stay ahead of the others,
// and an attempt must not read as a collection.
func TestRefEnstruCodesTakeTurnsWhateverTheirAttemptsDid(t *testing.T) {
	database, ctx := openMigrationDatabase(t)
	resetMigrationDatabase(t, ctx, database)
	provider := newProvider(t, database, os.DirFS("../../../migrations"))
	_, err := provider.UpTo(ctx, 20261103130000)
	require.NoError(t, err)
	// Codes registered under the previous release, which knows no attempts.
	_, err = database.ExecContext(ctx, `INSERT INTO ref_enstru_registry (ref_enstru_code, updated_at) VALUES
		('failing', NOW() - INTERVAL '3 years'), ('older', NOW() - INTERVAL '2 weeks'), ('newer', NOW() - INTERVAL '1 week')`)
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	pool, err := pgxpool.New(ctx, os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN"))
	require.NoError(t, err)
	defer pool.Close()
	queries := db.New(pool)

	order := func() ([]string, map[string]db.ListRefEnstruCodesRow) {
		rows, listErr := queries.ListRefEnstruCodes(ctx)
		require.NoError(t, listErr)
		codes, byCode := make([]string, len(rows)), make(map[string]db.ListRefEnstruCodesRow, len(rows))
		for i, row := range rows {
			codes[i], byCode[row.RefEnstruCode] = row.RefEnstruCode, row
		}
		return codes, byCode
	}
	codes, before := order()
	require.Equal(t, []string{"failing", "older", "newer"}, codes)

	require.NoError(t, queries.MarkRefEnstruAttempted(ctx, "failing"))
	codes, after := order()
	require.Equal(t, []string{"older", "newer", "failing"}, codes)
	require.Equal(t, before["failing"].CollectedAt, after["failing"].CollectedAt)

	require.NoError(t, queries.MarkRefEnstruAttempted(ctx, "older"))
	require.NoError(t, queries.MarkRefEnstruCollected(ctx, "older"))
	require.NoError(t, queries.CreateRefEnstruRegistry(ctx, "registered"))
	codes, after = order()
	require.Equal(t, []string{"newer", "failing", "older", "registered"}, codes)
	require.True(t, after["older"].CollectedAt.Time.After(before["older"].CollectedAt.Time))
}
