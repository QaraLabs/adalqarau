package contract

import (
	"context"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

const DefaultRegionBackfillBatchSize = 1000

type RegionBackfillResult = contractmodel.RegionBackfillResult

func (s *Service) BackfillContractRegionIDs(ctx context.Context, batchSize int) (RegionBackfillResult, error) {
	return s.repository.BackfillRegionIDs(ctx, batchSize)
}
