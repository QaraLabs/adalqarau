package acceleratedpayments

import (
	"context"
	"fmt"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ProblematicContract, error) {
	return s.repository.ListExportBatch(ctx, filter, afterID, limit)
}
func (s *Service) getProblematicContracts(ctx context.Context, filter export.GetIndicatorFilter) ([]analysis.ProblematicContract, error) {
	return s.repository.List(ctx, filter)
}
func (s *Service) getTotalProblematicContractsCount(ctx context.Context, filter export.GetIndicatorFilter) (int64, error) {
	return s.repository.Count(ctx, filter)
}
func (s *Service) updateProblematicContract(ctx context.Context, update common.UpdateRequest) error {
	return s.repository.Update(ctx, update)
}
func (s *Service) getLastUpdatedAt(ctx context.Context) (*time.Time, error) {
	value, err := s.repository.LastUpdatedAt(ctx)
	if err != nil {
		return nil, fmt.Errorf("get last updated at: %w", err)
	}
	return value, nil
}
