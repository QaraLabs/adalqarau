package contractfragmentation

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ContractFragmentation, error) {
	items, err := s.repository.ListExportBatch(ctx, filter, afterID, limit)
	if err != nil {
		return nil, err
	}
	return s.EnrichContractFragmentations(ctx, items)
}
