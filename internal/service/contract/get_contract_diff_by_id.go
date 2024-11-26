package contract

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/models"
)

func (s *Service) GetContractDiffByID(ctx context.Context, id int64) (models.ContractDiff, error) {
	diff, err := s.repo.GetContractDiffByID(ctx, id)
	if err != nil {
		return models.ContractDiff{}, err
	}
	return diff, nil
}
