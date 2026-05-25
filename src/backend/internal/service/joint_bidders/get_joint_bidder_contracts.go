package joint_bidders

import (
	"context"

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
	return s.repo.GetJointBidderContracts(ctx, bins, year, regions, limit, offset)
}
