package migrations

import (
	"os"
	"sync"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	companyindicators "github.com/QaraLabs/adalqarau/src/backend/internal/repository/company_indicators"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestCompanyReportRequesterHistory(t *testing.T) {
	database, ctx := openMigrationDatabase(t)
	resetMigrationDatabase(t, ctx, database)
	provider := newProvider(t, database, os.DirFS("../../../migrations"))
	_, err := provider.UpTo(ctx, 20260906121299)
	require.NoError(t, err)
	// Seed a released artifact before the forward migration to exercise backfill.
	_, err = database.ExecContext(ctx, `INSERT INTO company_reports
        (bin, report_date, regions_scope, indicators_scope, bucket, object_key, created_by, expires_at)
        VALUES ('123', CURRENT_DATE, '1', '2024:public:4', 'reports', 'shared.docx', 'author', NOW() + INTERVAL '24 hours')`)
	require.NoError(t, err)
	_, err = provider.Up(ctx)
	require.NoError(t, err)
	pool, err := pgxpool.New(ctx, os.Getenv("ADALQARAU_MIGRATION_INTEGRATION_DSN"))
	require.NoError(t, err)
	defer pool.Close()
	queries := db.New(pool)
	repo := companyindicators.NewCompanyIndicatorsRepository(queries)
	var count int
	require.NoError(t, database.QueryRowContext(ctx, `SELECT count(*) FROM company_report_requesters WHERE requested_by = 'author'`).Scan(&count))
	require.Equal(t, 1, count)

	// Concurrent cache hits and repeated requests must not duplicate history or artifacts.
	var wg sync.WaitGroup
	failures := make(chan error, 8)
	for range 8 {
		wg.Go(func() { failures <- repo.AddCompanyReportRequester(ctx, "reports", "shared.docx", "requester") })
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		require.NoError(t, err)
	}
	for _, user := range []string{"author", "requester"} {
		reports, listErr := repo.ListUserReports(ctx, user)
		require.NoError(t, listErr)
		require.Len(t, reports, 1)
		require.Equal(t, "shared.docx", reports[0].ObjectKey)
		require.Equal(t, "1", reports[0].RegionsScope)
	}
	reports, err := repo.ListUserReports(ctx, "unrelated")
	require.NoError(t, err)
	require.Empty(t, reports)
	require.NoError(t, database.QueryRowContext(ctx, `SELECT count(*) FROM company_reports WHERE created_by = 'author'`).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, database.QueryRowContext(ctx, `SELECT count(*) FROM company_report_requesters`).Scan(&count))
	require.Equal(t, 2, count)
	_, otherKey, _, err := repo.GetDailyCompanyReport(ctx, "123", time.Now().UTC(), "2", "2024:public:4")
	require.NoError(t, err)
	require.Empty(t, otherKey)

	// Expired metadata remains visible without a fresh URL until retention soft-deletes it.
	_, err = database.ExecContext(ctx, `UPDATE company_reports SET expires_at = NOW() - INTERVAL '1 second'`)
	require.NoError(t, err)
	require.Error(t, repo.AddCompanyReportRequester(ctx, "reports", "shared.docx", "late"))
	expired, err := repo.ListUserReports(ctx, "requester")
	require.NoError(t, err)
	require.Len(t, expired, 1)
	require.True(t, expired[0].ExpiresAt.Before(time.Now()))
	changed, err := queries.MarkExpiredCompanyReportDeleted(ctx, db.MarkExpiredCompanyReportDeletedParams{ID: expired[0].ID, Bucket: "reports", Key: "shared.docx"})
	require.NoError(t, err)
	require.EqualValues(t, 1, changed)
	reports, err = repo.ListUserReports(ctx, "requester")
	require.NoError(t, err)
	require.Empty(t, reports)
	require.Error(t, repo.AddCompanyReportRequester(ctx, "reports", "shared.docx", "late"))
	_, err = queries.DeleteCompanyReportByID(ctx, expired[0].ID)
	require.NoError(t, err)
	require.NoError(t, database.QueryRowContext(ctx, `SELECT count(*) FROM company_report_requesters`).Scan(&count))
	require.Zero(t, count)

	publish := func(objectKey, missingObjectKey string) bool {
		published, publishErr := repo.PublishDailyCompanyReport(ctx, "456", time.Now().UTC(), "2", "2024:public:4",
			"reports", objectKey, "new-author", missingObjectKey)
		require.NoError(t, publishErr)
		return published
	}
	require.True(t, publish("first.docx", ""))
	require.False(t, publish("second.docx", ""), "the report already published stays")
	require.False(t, publish("second.docx", "other.docx"))
	require.True(t, publish("new.docx", "first.docx"), "a report whose file is gone is replaced")
	require.NoError(t, repo.AddCompanyReportRequester(ctx, "reports", "new.docx", "new-requester"))
	cached, err := queries.GetDailyCompanyReport(ctx, db.GetDailyCompanyReportParams{Bin: "456", ReportDate: pgtype.Date{Time: time.Now().UTC(), Valid: true}, RegionsScope: "2", IndicatorsScope: "2024:public:4"})
	require.NoError(t, err)
	require.Equal(t, "new.docx", cached.ObjectKey)
	_, err = queries.DeleteAllExportsAndQueue(ctx, "reports")
	require.NoError(t, err)
	require.NoError(t, database.QueryRowContext(ctx, `SELECT count(*) FROM company_report_requesters`).Scan(&count))
	require.Zero(t, count)
}
