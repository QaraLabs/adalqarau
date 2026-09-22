package acceleratedpayments

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
)

func (s *Service) ListExportBatch(ctx context.Context, filter export.GetIndicatorFilter, afterID int64, limit int32) ([]analysis.ProblematicContract, error) {
	return s.repository.ListExportBatch(ctx, filter, afterID, limit)
}
