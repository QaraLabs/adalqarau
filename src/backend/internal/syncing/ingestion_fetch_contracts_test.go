package syncing

import (
	"context"
	"errors"
	"log/slog"
	"runtime"
	"sync"
	"testing"
	"time"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractIntakeLoopsReturnContextErrorOnCancellation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		run  func(context.Context, *IngestionService, *progressTracker) error
	}{
		{
			name: "date range",
			run: func(ctx context.Context, service *IngestionService, progress *progressTracker) error {
				return service.fetchContractsByDateLoop(ctx, nil, progress)
			},
		},
		{
			name: "fin year",
			run: func(ctx context.Context, service *IngestionService, progress *progressTracker) error {
				return service.fetchContractsByFinYearLoop(ctx, 2025, progress)
			},
		},
		{
			name: "archival fin year",
			run: func(ctx context.Context, service *IngestionService, progress *progressTracker) error {
				return service.fetchArchivalContractsByFinYearLoop(
					ctx,
					2025,
					progress,
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			err := tt.run(ctx, &IngestionService{logger: slog.New(slog.DiscardHandler)}, &progressTracker{})

			require.Equal(t, context.Canceled, err)
		})
	}
}

func TestFetchContractsCancellationDoesNotAdvanceCheckpoint(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	repository := &checkpointRepositoryStub{
		lastSyncTime: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		onSave:       cancel,
	}
	service := NewIngestionService(slog.New(slog.DiscardHandler), repository, businessConfigRepositoryStub{}, procurementClientStub{
		fetchContracts: func(context.Context, ProcurementFilter) ([]contractmodel.Contract, error) {
			return []contractmodel.Contract{{ID: 1}}, nil
		},
	}, &factStoreStub{})

	err := service.FetchContracts(ctx)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, repository.saveCalls)
	assert.Zero(t, repository.updateCalls)
}

func TestFetchAndSaveContractsPageReturnsContextErrorAfterSaveCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	repository := &checkpointRepositoryStub{onSave: cancel}
	service := NewIngestionService(slog.New(slog.DiscardHandler), repository, businessConfigRepositoryStub{}, procurementClientStub{
		fetchContracts: func(context.Context, ProcurementFilter) ([]contractmodel.Contract, error) {
			return []contractmodel.Contract{{ID: 1}}, nil
		},
	}, &factStoreStub{})

	_, err := service.FetchAndSaveContractsPage(
		ctx,
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC),
		0,
	)

	require.ErrorIs(t, err, context.Canceled)
}

func TestFetchContractsPageDoesNotRetryPermanentProcurementError(t *testing.T) {
	t.Parallel()

	attempts := 0
	service := NewIngestionService(slog.New(slog.DiscardHandler), &checkpointRepositoryStub{}, businessConfigRepositoryStub{}, procurementClientStub{
		fetchContracts: func(context.Context, ProcurementFilter) ([]contractmodel.Contract, error) {
			attempts++
			return nil, NewProcurementError(errors.New("bad request"), false, 0, false)
		},
	}, &factStoreStub{})

	_, err := service.FetchAndSaveContractsPage(t.Context(), time.Now(), time.Now(), 0)

	require.ErrorContains(t, err, "bad request")
	assert.Equal(t, 1, attempts)
}

func TestProgressTrackerConcurrentUpdates(t *testing.T) {
	t.Parallel()

	const (
		writerCount      = 8
		updatesPerWriter = 1_000
	)

	progress := &progressTracker{}
	start := make(chan struct{})
	writersDone := make(chan struct{})

	var writers sync.WaitGroup
	writers.Add(writerCount)
	for range writerCount {
		go func() {
			defer writers.Done()
			<-start
			for range updatesPerWriter {
				progress.add(1)
			}
		}()
	}

	go func() {
		writers.Wait()
		close(writersDone)
	}()

	close(start)

	var batchTotal int
	for {
		select {
		case <-writersDone:
			batch, _ := progress.takeBatch()
			batchTotal += batch
			wantTotal := writerCount * updatesPerWriter
			assert.Equal(t, wantTotal, progress.total())
			assert.Equal(t, wantTotal, batchTotal)
			return
		default:
			batch, _ := progress.takeBatch()
			batchTotal += batch
			runtime.Gosched()
		}
	}
}

type checkpointRepositoryStub struct {
	IngestionRepository

	lastSyncTime time.Time
	onSave       func()
	saveCalls    int
	updateCalls  int
}

func (r *checkpointRepositoryStub) GetLastSyncTime(context.Context, string) (time.Time, error) {
	return r.lastSyncTime, nil
}

func (r *checkpointRepositoryStub) Resolve(
	_ context.Context,
	contracts []contractmodel.Contract,
) ([]contractmodel.Contract, error) {
	r.saveCalls++
	if r.onSave != nil {
		r.onSave()
	}
	return contracts, nil
}

func (*checkpointRepositoryStub) MarkIngestion(context.Context) error { return nil }

func (r *checkpointRepositoryStub) UpdateLastSyncTime(context.Context, string, time.Time) error {
	r.updateCalls++
	return nil
}

type businessConfigRepositoryStub struct{}

func (businessConfigRepositoryStub) GetBusinessConfig(
	context.Context,
) (serviceconfig.BusinessConfig, error) {
	return serviceconfig.DefaultBusinessConfig(), nil
}

type procurementClientStub struct {
	fetchContracts          func(context.Context, ProcurementFilter) ([]contractmodel.Contract, error)
	fetchTenderParticipants func(context.Context, int64, int) ([]contractmodel.TenderParticipant, error)
}

func (s procurementClientStub) FetchContracts(
	ctx context.Context,
	filter ProcurementFilter,
) ([]contractmodel.Contract, error) {
	return s.fetchContracts(ctx, filter)
}

func (procurementClientStub) FetchArchivalContracts(
	context.Context,
	ProcurementFilter,
) ([]contractmodel.Contract, error) {
	return nil, nil
}

func (s procurementClientStub) FetchTenderParticipants(
	ctx context.Context,
	trdBuyID int64,
	limit int,
) ([]contractmodel.TenderParticipant, error) {
	if s.fetchTenderParticipants != nil {
		return s.fetchTenderParticipants(ctx, trdBuyID, limit)
	}
	return nil, nil
}
