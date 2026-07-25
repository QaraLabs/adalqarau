package minimaldumping

import (
	"context"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.MinimalDumpingContract, error) {
	return s.repository.ListExportBatch(ctx, filter, afterID, limit)
}
func (s *Service) getMinimalDumpingContracts(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.MinimalDumpingContract, error) {
	return s.repository.List(ctx, filter)
}
func (s *Service) getTotalMinimalDumpingContractsCount(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	return s.repository.Count(ctx, filter)
}
func (s *Service) updateMinimalDumpingContract(ctx context.Context, request common.UpdateRequest) error {
	return s.repository.Update(ctx, request)
}
func (s *Service) getLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	return s.repository.LastUpdatedAt(ctx)
}
