package contract

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/config"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContractIntakeLoopsReturnContextErrorOnCancellation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		run  func(context.Context, *Service, *progressTracker) error
	}{
		{
			name: "date range",
			run: func(ctx context.Context, service *Service, progress *progressTracker) error {
				return service.fetchContractsByDateLoop(ctx, config.Config{}, nil, progress)
			},
		},
		{
			name: "fin year",
			run: func(ctx context.Context, service *Service, progress *progressTracker) error {
				return service.fetchContractsByFinYearLoop(ctx, config.Config{}, 2025, progress)
			},
		},
		{
			name: "archival fin year",
			run: func(ctx context.Context, service *Service, progress *progressTracker) error {
				return service.fetchArchivalContractsByFinYearLoop(
					ctx,
					config.Config{},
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

			err := tt.run(ctx, &Service{}, &progressTracker{})

			require.Equal(t, context.Canceled, err)
		})
	}
}

func TestFetchContractsCancellationDoesNotAdvanceCheckpoint(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"Contract":[{"id":1}]}}`))
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithCancel(t.Context())
	repository := &checkpointRepositoryStub{
		lastSyncTime: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		onSave:       cancel,
	}
	service := NewContractService(repository, businessConfigRepositoryStub{})

	err := service.FetchContracts(ctx, config.Config{
		Api: config.ConfigApi{BaseUrl: server.URL},
	})

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, repository.saveCalls)
	assert.Zero(t, repository.updateCalls)
}

func TestFetchAndSaveContractsPageReturnsContextErrorAfterSaveCancellation(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"Contract":[{"id":1}]}}`))
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithCancel(t.Context())
	repository := &checkpointRepositoryStub{onSave: cancel}
	service := NewContractService(repository, businessConfigRepositoryStub{})

	_, err := service.FetchAndSaveContractsPage(
		ctx,
		config.Config{Api: config.ConfigApi{BaseUrl: server.URL}},
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC),
		0,
	)

	require.ErrorIs(t, err, context.Canceled)
}

func TestQueryContractsReturnsGraphQLErrors(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"errors":[{"message":"invalid filter"}]}`))
	}))
	t.Cleanup(server.Close)

	_, err := new(Service).queryContracts(
		t.Context(),
		config.Config{Api: config.ConfigApi{BaseUrl: server.URL}},
		Filter{Limit: 1},
	)

	require.EqualError(t, err, "fetch data: graphql errors: invalid filter")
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
	Repository

	lastSyncTime time.Time
	onSave       func()
	saveCalls    int
	updateCalls  int
}

func (r *checkpointRepositoryStub) GetLastSyncTime(context.Context, string) (time.Time, error) {
	return r.lastSyncTime, nil
}

func (r *checkpointRepositoryStub) Save(context.Context, []contractmodel.Contract, int) error {
	r.saveCalls++
	if r.onSave != nil {
		r.onSave()
	}
	return nil
}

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
