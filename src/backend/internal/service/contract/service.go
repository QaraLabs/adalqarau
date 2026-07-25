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
	repository Repository
	configRepo ConfigRepository
}

func (s *Service) WithRepositoryForExport(repository Repository) *Service {
	clone := *s
	clone.repository = repository
	return &clone
}

func NewContractService(repository Repository, configRepo ConfigRepository) *Service {
	return &Service{repository: repository, configRepo: configRepo}
}

func (s *Service) GetLastSyncTime(ctx context.Context, entityType string) (time.Time, error) {
	return s.repository.GetLastSyncTime(ctx, entityType)
}

func (s *Service) UpdateLastSyncTime(ctx context.Context, entityType string, syncTime time.Time) error {
	return s.repository.UpdateLastSyncTime(ctx, entityType, syncTime)
}
