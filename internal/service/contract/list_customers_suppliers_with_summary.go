package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) ListCustomersSuppliersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSupplier, int64, error) {
	return s.repo.ListCustomersSuppliersWithSummary(ctx, limit, offset, sortCriteria)
}
