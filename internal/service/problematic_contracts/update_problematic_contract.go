package problematic_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) UpdateProblematicContract(
	ctx context.Context,
	updateRequest models.UpdateRequest,
) error {
	return s.repo.UpdateProblematicContract(ctx, updateRequest)
}
