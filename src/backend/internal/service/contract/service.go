package contract

import (
	"context"
	"errors"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

// ProcurementError carries retry semantics across the ingestion port without
// coupling the service to a particular HTTP adapter.
type ProcurementError struct {
	Err          error
	CanRetry     bool
	After        time.Duration
	AuthRejected bool
}

func (e *ProcurementError) Error() string             { return e.Err.Error() }
func (e *ProcurementError) Unwrap() error             { return e.Err }
func (e *ProcurementError) Retryable() bool           { return e.CanRetry }
func (e *ProcurementError) RetryAfter() time.Duration { return e.After }
func (e *ProcurementError) Authentication() bool      { return e.AuthRejected }

// NewProcurementError classifies a procurement source failure for retries.
func NewProcurementError(err error, retryable bool, retryAfter time.Duration, authRejected bool) error {
	if err == nil {
		return nil
	}
	return &ProcurementError{Err: err, CanRetry: retryable, After: retryAfter, AuthRejected: authRejected}
}

// IsProcurementRetryable defaults unknown failures to retryable.
func IsProcurementRetryable(err error) bool {
	var classified interface{ Retryable() bool }
	return !errors.As(err, &classified) || classified.Retryable()
}

// ProcurementRetryAfter returns an upstream-requested delay when present.
func ProcurementRetryAfter(err error) time.Duration {
	var classified interface{ RetryAfter() time.Duration }
	if errors.As(err, &classified) {
		return classified.RetryAfter()
	}
	return 0
}

// IsProcurementAuthenticationError reports rejected or expired source credentials.
func IsProcurementAuthenticationError(err error) bool {
	var classified interface{ Authentication() bool }
	return errors.As(err, &classified) && classified.Authentication()
}

var _ error = (*ProcurementError)(nil)

//go:generate minimock -i ConfigRepository -o ./mocks -s "_mock.go"
type ConfigRepository interface {
	GetBusinessConfig(ctx context.Context) (serviceconfig.BusinessConfig, error)
}

// ProcurementClient is the outbound port used by contract ingestion. Transport,
// authentication, GraphQL documents, and response decoding belong to its adapter.
type ProcurementClient interface {
	FetchContracts(context.Context, ProcurementFilter) ([]contract.Contract, error)
	FetchArchivalContracts(context.Context, ProcurementFilter) ([]contract.Contract, error)
	FetchTenderParticipants(context.Context, int64, int) ([]contract.TenderParticipant, error)
}

type Repository interface {
	GetContracts(context.Context, export.GetIndicatorFilter) ([]contract.Contract, int, error)
	ListContractsExportBatch(context.Context, export.GetIndicatorFilter, int64, int32) ([]contract.Contract, error)
	ListContractPaymentsExportBatch(context.Context, export.GetIndicatorFilter, int64, string, int32) ([]contract.Payment, error)
	GetContractPayments(context.Context) ([]contract.Payment, int, error)
	// Save returns the contracts as stored: deduplicated and enriched.
	Save(context.Context, []contract.Contract, int) ([]contract.Contract, error)
	SaveTenderParticipants(context.Context, int64, []contract.TenderParticipant) error
	GetLastSyncTime(context.Context, string) (time.Time, error)
	UpdateLastSyncTime(context.Context, string, time.Time) error
	BackfillRegionIDs(context.Context, int) (contract.RegionBackfillResult, error)
}

// FactMirror receives every fact the ingestion pipeline stores, so a second
// store holds the same data. Calls must be safe to repeat: a page is sent
// again whenever its sync chunk is retried.
type FactMirror interface {
	IngestContracts(context.Context, []contract.Contract) error
	IngestTenderParticipants(context.Context, int64, []contract.TenderParticipant) error
}

type Service struct {
	repository        Repository
	configRepo        ConfigRepository
	procurementClient ProcurementClient
	// mirror is nil when no second store is configured.
	mirror FactMirror
}

func NewContractService(repository Repository, configRepo ConfigRepository) *Service {
	return &Service{
		repository: repository,
		configRepo: configRepo,
	}
}

// NewIngestionService creates the contract service with its procurement source.
// Use NewContractService for read-only API and export composition.
func NewIngestionService(
	repository Repository,
	configRepo ConfigRepository,
	procurementClient ProcurementClient,
) *Service {
	service := NewContractService(repository, configRepo)
	service.procurementClient = procurementClient
	return service
}

// NewMirroringIngestionService is NewIngestionService with a second store that
// receives every saved fact. A mirror failure fails the save: the sync chunk
// is retried, which keeps both stores complete instead of letting them drift.
func NewMirroringIngestionService(
	repository Repository,
	configRepo ConfigRepository,
	procurementClient ProcurementClient,
	mirror FactMirror,
) *Service {
	service := NewIngestionService(repository, configRepo, procurementClient)
	service.mirror = mirror
	return service
}

func (s *Service) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	return s.repository.GetLastSyncTime(ctx, entityType)
}

func (s *Service) UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error {
	return s.repository.UpdateLastSyncTime(ctx, entityType, syncTime)
}
