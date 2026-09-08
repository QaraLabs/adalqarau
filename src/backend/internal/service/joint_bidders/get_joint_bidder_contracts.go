package jointbidders

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (s *Service) GetJointBidderContracts(ctx context.Context, bins []string, year int32, month *int32, regions []int32, limit, offset int32) ([]contract.Contract, int64, error) {
	return s.repository.GetJointBidderContracts(ctx, bins, year, month, regions, limit, offset)
}
