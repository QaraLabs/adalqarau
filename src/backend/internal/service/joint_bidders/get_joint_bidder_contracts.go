package joint_bidders

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (s *Service) GetJointBidderContracts(
	ctx context.Context,
	bins []string,
	year int32,
	regions []int32,
	limit int32,
	offset int32,
) ([]contract.Contract, int64, error) {
	const op = "joint_bidders.Service.GetJointBidderContracts"

	contracts, total, err := s.repo.GetJointBidderContracts(ctx, bins, year, regions, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("%s: %w", op, err)
	}

	return contracts, total, nil
}
