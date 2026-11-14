package syncing

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/infrastructure/logging"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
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

// IsProcurementUnavailable reports a source that failed to answer: an outage,
// throttling, or a broken response, as opposed to a request it rejected or a
// failure on our side. Such a failure clears up without anyone acting on it.
func IsProcurementUnavailable(err error) bool {
	var classified *ProcurementError
	return errors.As(err, &classified) && classified.Retryable() && !classified.Authentication()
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

// IngestionRepository holds what ingestion keeps next to the facts: the reference data
// contracts are resolved against, and the ingestion bookkeeping.
type IngestionRepository interface {
	// Resolve returns the contracts to store: deduplicated and enriched.
	Resolve(context.Context, []contract.Contract) ([]contract.Contract, error)
	// MarkIngestion records that facts are changing. Every write is bracketed
	// by two marks.
	MarkIngestion(context.Context) error
	GetLastSyncTime(context.Context, string) (time.Time, error)
	UpdateLastSyncTime(context.Context, string, time.Time) error
}

// FactStore receives the facts the ingestion pipeline fetches. Calls must be
// safe to repeat: a page is sent again whenever its sync chunk is retried.
type FactStore interface {
	IngestContracts(context.Context, []contract.Contract) error
	IngestTenderParticipants(context.Context, int64, []contract.TenderParticipant) error
}

type IngestionService struct {
	logger            *slog.Logger
	repository        IngestionRepository
	configRepo        ConfigRepository
	procurementClient ProcurementClient
	facts             FactStore
}

// NewContractService creates the part of the service that only reads the sync
// bookkeeping. Use NewIngestionService to fetch and store contracts.
func NewContractService(logger *slog.Logger, repository IngestionRepository, configRepo ConfigRepository) *IngestionService {
	return &IngestionService{
		logger:     logging.Required(logger),
		repository: repository,
		configRepo: configRepo,
	}
}

// NewIngestionService creates the contract service with its procurement source
// and the store of the facts it fetches. A failed store fails the page, so the
// sync chunk is retried.
func NewIngestionService(
	logger *slog.Logger,
	repository IngestionRepository,
	configRepo ConfigRepository,
	procurementClient ProcurementClient,
	facts FactStore,
) *IngestionService {
	service := NewContractService(logger, repository, configRepo)
	service.procurementClient = procurementClient
	service.facts = facts
	return service
}

func (s *IngestionService) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	return s.repository.GetLastSyncTime(ctx, entityType)
}

func (s *IngestionService) UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error {
	return s.repository.UpdateLastSyncTime(ctx, entityType, syncTime)
}
