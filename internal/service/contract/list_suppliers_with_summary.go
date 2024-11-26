package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) ListSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.SupplierSummary, int64, error) {
	return s.repo.ListSuppliersWithSummary(ctx, limit, offset, sortCriteria)
}
