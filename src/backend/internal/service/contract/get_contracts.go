package contract

import (
	"context"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) GetContracts(ctx context.Context, filter export.GetIndicatorFilter) ([]contractmodel.Contract, int, error) {
	return s.repository.GetContracts(ctx, filter)
}

func (s *Service) ListContractsExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]contractmodel.Contract, error) {
	return s.repository.ListContractsExportBatch(ctx, filter, afterID, limit)
}

func (s *Service) ListContractPaymentsExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterContractID int64, afterPayDate string, limit int32) ([]contractmodel.Payment, error) {
	return s.repository.ListContractPaymentsExportBatch(ctx, filter, afterContractID, afterPayDate, limit)
}

func (s *Service) GetContractPayments(ctx context.Context) ([]contractmodel.Payment, int, error) {
	return s.repository.GetContractPayments(ctx)
}
