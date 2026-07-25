package contractfragmentation

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ContractFragmentation, error) {
	items, err := s.repository.ListExportBatch(ctx, filter, afterID, limit)
	if err != nil {
		return nil, err
	}
	return s.EnrichContractFragmentations(ctx, items)
}
func (s *Service) getContractFragmentations(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ContractFragmentation, error) {
	return s.repository.List(ctx, filter)
}
func (s *Service) getDefaultContractFragmentations(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ContractFragmentation, int, error) {
	return s.repository.DefaultList(ctx, filter)
}
func (s *Service) getTotalContractFragmentationsCount(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	return s.repository.Count(ctx, filter)
}
func (s *Service) getContractFragmentationContracts(ctx context.Context, ids []int64, minSum, maxSum float64) (map[int64][]analysis.ContractFragmentationContract, error) {
	return s.repository.Contracts(ctx, ids, minSum, maxSum)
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
func (s *Service) getLastProcessedID(ctx context.Context, entityType string) (int64, error) {
	return s.repository.LastProcessedID(ctx, entityType)
}
func (s *Service) updateLastProcessedID(ctx context.Context, entityType string, id int64) error {
	return s.repository.UpdateLastProcessedID(ctx, entityType, id)
}
func (s *Service) getMaxContractID(ctx context.Context) (int64, error) {
	return s.repository.MaxContractID(ctx)
}
func (s *Service) processContractFragmentations(ctx context.Context, monthRange int, minSum, maxSum float64) error {
	return s.repository.Process(ctx, monthRange, minSum, maxSum)
}
func (s *Service) updateContractFragmentation(ctx context.Context, request common.UpdateRequest) error {
	return s.repository.Update(ctx, request)
}
