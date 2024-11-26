package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) ListCustomersWithSummary(ctx context.Context, limit, offset int, sortCriteria []string) ([]models.CustomerSummary, int64, error) {
	return s.repo.ListCustomersWithSummary(ctx, limit, offset, sortCriteria)
}
