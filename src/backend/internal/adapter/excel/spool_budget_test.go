package excel

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/stretchr/testify/require"
)

func testSpoolBudget(t *testing.T, config SpoolBudgetConfig) *SpoolBudget {
	t.Helper()
	budget, err := NewSpoolBudget(config)
	require.NoError(t, err)
	budget.freeBytes = func(string) (int64, error) { return 1 << 40, nil }
	return budget
}

func TestSpoolBudgetEnforcesGlobalAndConcurrencyReservations(t *testing.T) {
	directory := t.TempDir()
	config := SpoolBudgetConfig{
		Directory:         directory,
		PerExportMaxBytes: 100,
		GlobalMaxBytes:    200,
		MinFreeBytes:      10,
		MaxConcurrent:     2,
	}
	first := testSpoolBudget(t, config)
	second := testSpoolBudget(t, config)
	third := testSpoolBudget(t, config)

	firstReservation, err := first.acquire(t.Context())
	require.NoError(t, err)
	secondReservation, err := second.acquire(t.Context())
	require.NoError(t, err)
	_, err = third.acquire(t.Context())
	require.ErrorContains(t, err, "concurrency budget exhausted")
	require.NoError(t, firstReservation.release())
	thirdReservation, err := third.acquire(t.Context())
	require.NoError(t, err)
	require.NoError(t, secondReservation.release())
	require.NoError(t, thirdReservation.release())

	reservations, err := filepath.Glob(filepath.Join(directory, spoolReservationGlob))
	require.NoError(t, err)
	require.Empty(t, reservations)
}

func TestSpoolBudgetAdmissionCleansFilesFromCrashedReservation(t *testing.T) {
	directory := t.TempDir()
	reservation, err := os.CreateTemp(directory, spoolReservationGlob)
	require.NoError(t, err)
	_, err = reservation.WriteString("100\n")
	require.NoError(t, err)
	require.NoError(t, reservation.Close())
	staleSpool := filepath.Join(
		directory,
		"adalqarau-all-indicators-"+filepath.Base(reservation.Name())+"-contracts-stale",
	)
	require.NoError(t, os.WriteFile(staleSpool, []byte("stale"), 0o600))
	staleWorkspace := filepath.Join(directory, "adalqarau-export-"+filepath.Base(reservation.Name()))
	require.NoError(t, os.Mkdir(staleWorkspace, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(staleWorkspace, "source-contracts"), []byte("source"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(staleWorkspace, "excelize-workbook"), []byte("workbook"), 0o600))
	budget := testSpoolBudget(t, SpoolBudgetConfig{
		Directory:         directory,
		PerExportMaxBytes: 100,
		GlobalMaxBytes:    100,
		MinFreeBytes:      0,
		MaxConcurrent:     1,
	})

	active, err := budget.acquire(t.Context())
	require.NoError(t, err)
	require.NoFileExists(t, staleSpool)
	require.NoDirExists(t, staleWorkspace)
	require.NoFileExists(t, reservation.Name())
	require.NoError(t, active.release())
}

func TestSpoolBudgetRejectsInsufficientFreeSpaceBeforeCreatingSpools(t *testing.T) {
	directory := t.TempDir()
	budget := testSpoolBudget(t, SpoolBudgetConfig{
		Directory:         directory,
		PerExportMaxBytes: 100,
		GlobalMaxBytes:    200,
		MinFreeBytes:      50,
		MaxConcurrent:     2,
	})
	budget.freeBytes = func(string) (int64, error) { return 149, nil }

	_, err := budget.acquire(t.Context())
	require.ErrorContains(t, err, "insufficient spool filesystem space")
	matches, globErr := filepath.Glob(filepath.Join(directory, "adalqarau-all-indicators-*"))
	require.NoError(t, globErr)
	require.Empty(t, matches)
}

func TestQuotaWriterStopsAtPerExportLimit(t *testing.T) {
	var destination bytes.Buffer
	writer := &quotaWriter{writer: &destination, remaining: 4}

	n, err := writer.Write([]byte("abcdef"))
	require.Equal(t, 4, n)
	require.ErrorContains(t, err, "quota exceeded")
	require.Equal(t, "abcd", destination.String())
}

func TestAllIndicatorsQuotaAbortsBeforeWorkspaceCrossesLimit(t *testing.T) {
	const limit = int64(4096)
	directory := t.TempDir()
	budget := testSpoolBudget(t, SpoolBudgetConfig{
		Directory: directory, PerExportMaxBytes: limit, GlobalMaxBytes: limit,
		MinFreeBytes: 1024, MaxConcurrent: 1,
	})
	opened := allIndicatorsSourcesForTest()
	var peak int64
	opened.Contracts = func(_ context.Context, yield func([]contract.Contract) error) error {
		// Random, so that compressing the spool does not shrink it below the limit.
		address := make([]byte, 32<<10)
		_, _ = rand.Read(address)
		err := yield([]contract.Contract{{ID: 1, CustomerLegalAddress: string(address)}})
		peak = workspaceUsage(t, directory)
		return err
	}
	sources := AllIndicatorsSources{
		SpoolBudget: budget,
		Open: func(context.Context) (AllIndicatorsSources, func() error, error) {
			return opened, func() error { return nil }, nil
		},
	}

	reader, err := GenerateAllIndicatorsExcelStream(t.Context(), sources)
	require.NoError(t, err)
	_, err = io.Copy(io.Discard, reader)
	require.ErrorContains(t, err, "quota exceeded")
	require.Positive(t, peak)
	require.LessOrEqual(t, peak, limit)
	matches, err := filepath.Glob(filepath.Join(directory, "adalqarau-export-*"))
	require.NoError(t, err)
	require.Empty(t, matches)
}

func TestSpoolBudgetCleansWorkspaceAfterProcessCrash(t *testing.T) {
	if os.Getenv("ADALQARAU_SPOOL_CRASH_HELPER") == "1" {
		directory := os.Getenv("ADALQARAU_SPOOL_CRASH_DIRECTORY")
		budget, err := NewSpoolBudget(SpoolBudgetConfig{
			Directory: directory, PerExportMaxBytes: 4096, GlobalMaxBytes: 4096, MaxConcurrent: 1,
		})
		if err != nil {
			os.Exit(2)
		}
		ctx, _, err := budget.Begin(context.Background())
		if err != nil {
			os.Exit(3)
		}
		session, ok := spoolSessionFromContext(ctx)
		if !ok {
			os.Exit(4)
		}
		if err = os.WriteFile(filepath.Join(session.reservation.directory, "partial"), bytes.Repeat([]byte("x"), 1024), 0o600); err != nil {
			os.Exit(5)
		}
		os.Exit(0)
	}

	directory := t.TempDir()
	command := exec.Command(os.Args[0], "-test.run=^TestSpoolBudgetCleansWorkspaceAfterProcessCrash$")
	command.Env = append(os.Environ(),
		"ADALQARAU_SPOOL_CRASH_HELPER=1",
		"ADALQARAU_SPOOL_CRASH_DIRECTORY="+directory,
	)
	require.NoError(t, command.Run())
	staleReservations, err := filepath.Glob(filepath.Join(directory, spoolReservationGlob))
	require.NoError(t, err)
	require.Len(t, staleReservations, 1)
	staleWorkspaces, err := filepath.Glob(filepath.Join(directory, "adalqarau-export-*"))
	require.NoError(t, err)
	require.Len(t, staleWorkspaces, 1)
	require.Equal(t, int64(1024), workspaceUsage(t, directory))

	budget := testSpoolBudget(t, SpoolBudgetConfig{
		Directory: directory, PerExportMaxBytes: 4096, GlobalMaxBytes: 4096, MaxConcurrent: 1,
	})
	reservation, err := budget.acquire(t.Context())
	require.NoError(t, err)
	require.NoFileExists(t, staleReservations[0])
	require.NoDirExists(t, staleWorkspaces[0])
	require.NoError(t, reservation.release())
}

func workspaceUsage(t *testing.T, directory string) int64 {
	t.Helper()
	workspaces, err := filepath.Glob(filepath.Join(directory, "adalqarau-export-*"))
	require.NoError(t, err)
	var total int64
	for _, workspace := range workspaces {
		err = filepath.WalkDir(workspace, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil || entry.IsDir() {
				return walkErr
			}
			info, infoErr := entry.Info()
			if infoErr == nil {
				total += info.Size()
			}
			return infoErr
		})
		require.NoError(t, err)
	}
	return total
}

func TestPrepareAllIndicatorsSourcesCleansSpoolsAfterSourceFailure(t *testing.T) {
	directory := t.TempDir()
	budget := testSpoolBudget(t, SpoolBudgetConfig{
		Directory:         directory,
		PerExportMaxBytes: 1024,
		GlobalMaxBytes:    1024,
		MinFreeBytes:      0,
		MaxConcurrent:     1,
	})
	sources := AllIndicatorsSources{
		SpoolBudget: budget,
		Open: func(context.Context) (AllIndicatorsSources, func() error, error) {
			return AllIndicatorsSources{
				ContractDiffs: func(context.Context, func([]analysis.ContractDiff) error) error {
					return io.ErrUnexpectedEOF
				},
			}, func() error { return nil }, nil
		},
	}

	_, _, err := prepareAllIndicatorsSources(t.Context(), sources)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	entries, readErr := os.ReadDir(directory)
	require.NoError(t, readErr)
	for _, entry := range entries {
		require.NotContains(t, entry.Name(), "contract-diffs")
		require.NotContains(t, entry.Name(), "reservation")
	}
}
