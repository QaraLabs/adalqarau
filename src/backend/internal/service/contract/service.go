package contract

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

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
	Save(context.Context, []contract.Contract, int) error
	SaveTenderParticipants(context.Context, []contract.TenderParticipant) error
	GetLastSyncTime(context.Context, string) (time.Time, error)
	UpdateLastSyncTime(context.Context, string, time.Time) error
	BackfillRegionIDs(context.Context, int) (contract.RegionBackfillResult, error)
}

type Service struct {
	repository        Repository
	configRepo        ConfigRepository
	procurementClient ProcurementClient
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

func (s *Service) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	return s.repository.GetLastSyncTime(ctx, entityType)
}

func (s *Service) UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error {
	return s.repository.UpdateLastSyncTime(ctx, entityType, syncTime)
}
