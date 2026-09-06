package unloadexcel

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/adapter/excel"
	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	dumpingrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/super_dumping"
	snapshotrepo "github.com/QaraLabs/adalqarau/src/backend/internal/repository/unload_excel"
	dumpingservice "github.com/QaraLabs/adalqarau/src/backend/internal/service/super_dumping"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestIndividualIndicatorSnapshotSurvivesPublication(t *testing.T) {
	pool := individualSnapshotDatabase(t)
	_, err := pool.Exec(t.Context(), `UPDATE indicators.super_dumping SET dumping_percentage = id, customer_bin = '', supplier_bin = ''`)
	require.NoError(t, err)
	var rows []analysis.DumpingContract
	renderer := &snapshotDumpingRenderer{afterBatch: func(batch []analysis.DumpingContract) error {
		rows = append(rows, batch...)
		if len(rows) != int(allIndicatorsExportBatchSize) {
			return nil
		}
		// Atomically publish a changed generation: shift ordering, remove eligibility,
		// delete/insert evidence, and replace values still due on later pages.
		_, mutationErr := pool.Exec(t.Context(), `
   BEGIN;
   DELETE FROM indicators.super_dumping WHERE id = 4005;
   INSERT INTO indicators.super_dumping SELECT 5000, 0, 2, 9, 'method', '', '', 1, 2024, now(), false, NULL;
   UPDATE indicators.super_dumping SET dumping_percentage = 9000 WHERE id = 1;
   UPDATE indicators.super_dumping SET hidden = true WHERE id = 3000;
   UPDATE indicators.super_dumping SET region_id = 2 WHERE id = 3001;
   UPDATE indicators.super_dumping SET total_contract_sum = 99 WHERE id > 2000;
   COMMIT;`)
		return mutationErr
	}}
	service := individualSnapshotService(pool, renderer)
	reader, _, err := service.handleDumpingContracts(t.Context(), individualSnapshotUnload())
	require.NoError(t, err)
	defer reader.Close()
	workbook, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NotEmpty(t, workbook)
	require.Len(t, rows, allIndicatorsIntegrationRows)
	for i, row := range rows {
		require.Equal(t, int64(i+1), row.ID)
		require.Equal(t, float64(i+1), row.DumpingPercentage)
		require.Equal(t, float64(1), row.TotalContractSum)
	}
	require.Eventually(t, func() bool { return pool.Stat().AcquiredConns() == 0 }, time.Second, 10*time.Millisecond)
	// A fresh extraction sees the published generation, proving the old view was
	// the transaction's snapshot rather than stale service/cache data.
	renderer.afterBatch = func(batch []analysis.DumpingContract) error { rows = append(rows, batch...); return nil }
	rows = nil
	reader, _, err = service.handleDumpingContracts(t.Context(), individualSnapshotUnload())
	require.NoError(t, err)
	defer reader.Close()
	_, err = io.Copy(io.Discard, reader)
	require.NoError(t, err)
	require.Len(t, rows, allIndicatorsIntegrationRows-2)
	require.Equal(t, int64(5000), rows[0].ID)
	require.Equal(t, int64(1), rows[len(rows)-1].ID)
	require.Eventually(t, func() bool { return pool.Stat().AcquiredConns() == 0 }, time.Second, 10*time.Millisecond)
}

func TestIndividualIndicatorSnapshotReleasesOnFailureAndRetries(t *testing.T) {
	pool := individualSnapshotDatabase(t)
	_, setupErr := pool.Exec(t.Context(), `UPDATE indicators.super_dumping SET customer_bin = '', supplier_bin = ''`)
	require.NoError(t, setupErr)
	yieldFailure := errors.New("workbook row failed")
	for _, scenario := range []string{"deadline", "cancellation", "renderer"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			renderer := &snapshotDumpingRenderer{}
			service := individualSnapshotService(pool, renderer)
			expected := error(yieldFailure)
			switch scenario {
			case "deadline":
				service.allIndicatorsDeadline = 50 * time.Millisecond
				expected = context.DeadlineExceeded
				renderer.afterBatch = func([]analysis.DumpingContract) error { <-time.After(100 * time.Millisecond); return nil }
			case "cancellation":
				expected = context.Canceled
				renderer.afterBatch = func([]analysis.DumpingContract) error { cancel(); return nil }
			case "renderer":
				renderer.afterBatch = func([]analysis.DumpingContract) error { return yieldFailure }
			}
			reader, _, err := service.handleDumpingContracts(ctx, individualSnapshotUnload())
			require.NoError(t, err)
			defer reader.Close()
			_, err = io.Copy(io.Discard, reader)
			require.ErrorIs(t, err, expected)
			require.Eventually(t, func() bool { return pool.Stat().AcquiredConns() == 0 }, time.Second, 10*time.Millisecond)
			renderer.afterBatch = nil
			service.allIndicatorsDeadline = time.Minute
			reader, _, err = service.handleDumpingContracts(t.Context(), individualSnapshotUnload())
			require.NoError(t, err)
			defer reader.Close()
			_, err = io.Copy(io.Discard, reader)
			require.NoError(t, err)
			require.Eventually(t, func() bool { return pool.Stat().AcquiredConns() == 0 }, time.Second, 10*time.Millisecond)
		})
	}
}

func individualSnapshotDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("ALL_INDICATORS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("ALL_INDICATORS_TEST_DATABASE_URL is not set; CI requires this test to pass")
	}
	pool := createAllIndicatorsIntegrationDatabase(t, databaseURL)
	createAllIndicatorsIntegrationFixture(t, pool)
	return pool
}

func individualSnapshotService(pool *pgxpool.Pool, renderer WorkbookRenderer) *Service {
	repository := snapshotrepo.NewAllIndicatorsSnapshotRepository(pool, func(tx pgx.Tx) snapshotrepo.AllIndicatorsQueries { return db.New(tx) })
	return &Service{secretKey: "snapshot-test", workbookRenderer: renderer, allIndicatorsDeadline: time.Minute,
		openIndicatorSnapshot: func(ctx context.Context, deadline time.Duration) (IndicatorExportSources, func() error, error) {
			snapshot, err := repository.Open(ctx, deadline)
			if err != nil {
				return IndicatorExportSources{}, nil, err
			}
			queries := db.New(snapshot.Transaction())
			return IndicatorExportSources{DumpingContracts: dumpingservice.NewDumpingContractsService(dumpingrepo.NewRepository(queries), nil, nil, nil)}, snapshot.Close, nil
		}}
}

func individualSnapshotUnload() export.Unload {
	return export.Unload{ID: 1, Indicator: export.IndicatorDumpingContracts, Request: export.GetIndicatorFilter{
		Year: 2024, Regions: region.Regions{region.Region(1)}, IsFetchAll: true, SortCriteria: []string{"dumping_percentage ASC"},
	}}
}

type snapshotDumpingRenderer struct {
	WorkbookRenderer
	afterBatch func([]analysis.DumpingContract) error
}

func (r *snapshotDumpingRenderer) DumpingContracts(ctx context.Context, source BatchSource[analysis.DumpingContract]) (*io.PipeReader, error) {
	return excel.GenerateDumpingContractBatchesExcelStream(ctx, func(ctx context.Context, yield func([]analysis.DumpingContract) error) error {
		return source(ctx, func(batch []analysis.DumpingContract) error {
			if r.afterBatch != nil {
				if err := r.afterBatch(batch); err != nil {
					return err
				}
			}
			return yield(batch)
		})
	})
}
