package dumping_contracts

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) UpdateDumpingContract(
	ctx context.Context,
	updateRequest models.UpdateRequest,
) error {
	return s.repo.UpdateDumpingContract(ctx, updateRequest)
}
