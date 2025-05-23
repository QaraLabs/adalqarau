package contract_diff

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) UpdateContractDiff(
	ctx context.Context,
	updateRequest models.UpdateRequest,
) error {
	if err := s.repo.UpdateContractDiff(ctx, updateRequest); err != nil {
		return err
	}
	return nil
}
