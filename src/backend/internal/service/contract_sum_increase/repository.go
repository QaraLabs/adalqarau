package contractsumincrease

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ContractDiff, error) {
	items, err := s.repository.ListExportBatch(ctx, filter, afterID, limit)
	if err != nil {
		return nil, err
	}
	return s.EnrichContractDiffs(ctx, items)
}

func (s *Service) getContractDiffs(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ContractDiff, error) {
	return s.repository.List(ctx, filter)
}
func (s *Service) getTotalContractDiffsCount(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	return s.repository.Count(ctx, filter)
}
func (s *Service) processContractDiffs(ctx context.Context, percentageThreshold, sumThreshold float64) error {
	return s.repository.Process(ctx, percentageThreshold, sumThreshold)
}
func (s *Service) updateContractDiff(ctx context.Context, request common.UpdateRequest) error {
	return s.repository.Update(ctx, request)
}
func (s *Service) getContractDiffByRootID(ctx context.Context, rootContractID int64) (*analysis.ContractDiff, error) {
	return s.repository.GetByRootID(ctx, rootContractID)
}
func (s *Service) getContractsByRootID(ctx context.Context, rootContractID int64) ([]contractmodel.Contract, error) {
	return s.repository.ContractsByRootID(ctx, rootContractID)
}
func (s *Service) getAvailableYears(ctx context.Context) ([]int32, error) {
	return s.repository.AvailableYears(ctx)
}
func (s *Service) getAvailableFaktTradeMethods(ctx context.Context) ([]string, error) {
	return s.repository.AvailableTradeMethods(ctx)
}
func (s *Service) getLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return s.repository.LastUpdatedAt(ctx)
}
