package contract

import (
	"context"
	"fmt"
	"log/slog"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/tools/logger"
)

const DefaultRegionBackfillBatchSize = 1000

type RegionBackfillResult struct {
	Scanned    int64
	Resolved   int64
	Updated    int64
	Unresolved int64
}

type contractRegionBackfillRepository interface {
	GetContractsWithoutRegion(
		ctx context.Context,
		afterID int64,
		limit int,
	) ([]contractmodel.RegionBackfillCandidate, error)
	UpdateContractRegionIDs(
		ctx context.Context,
		regionIDsByContractID map[int64]int32,
	) (int64, error)
}

func (s *Service) BackfillContractRegionIDs(
	ctx context.Context,
	batchSize int,
) (RegionBackfillResult, error) {
	const op = "contract.Service.BackfillContractRegionIDs"

	backfillRepo, ok := s.repo.(contractRegionBackfillRepository)
	if !ok {
		return RegionBackfillResult{}, fmt.Errorf(
			"%s: repository does not support contract region backfill",
			op,
		)
	}

	if batchSize <= 0 {
		batchSize = DefaultRegionBackfillBatchSize
	}

	regions, err := s.repo.GetAllRegions(ctx)
	if err != nil {
		return RegionBackfillResult{}, fmt.Errorf("%s: get regions: %w", op, err)
	}
	regionMap := s.buildSaveContractRegionMap(regions)

	var result RegionBackfillResult
	var afterID int64
	for {
		candidates, getErr := backfillRepo.GetContractsWithoutRegion(ctx, afterID, batchSize)
		if getErr != nil {
			return result, fmt.Errorf("%s: %w", op, getErr)
		}
		if len(candidates) == 0 {
			return result, nil
		}

		updates := make(map[int64]int32, len(candidates))
		for _, candidate := range candidates {
			result.Scanned++
			afterID = candidate.ID

			regionID := s.determineRegionID(candidate.CustomerLegalAddress, regionMap)
			if regionID == 0 {
				result.Unresolved++
				continue
			}

			result.Resolved++
			updates[candidate.ID] = regionID
		}

		updated, updateErr := backfillRepo.UpdateContractRegionIDs(ctx, updates)
		if updateErr != nil {
			return result, fmt.Errorf("%s: %w", op, updateErr)
		}
		result.Updated += updated

		logger.Info(
			ctx,
			"Contract region backfill batch processed",
			slog.Int64("scanned", result.Scanned),
			slog.Int64("resolved", result.Resolved),
			slog.Int64("updated", result.Updated),
			slog.Int64("unresolved", result.Unresolved),
			slog.Int64("last_contract_id", afterID),
			logger.WithOperation(op),
		)

		if len(candidates) < batchSize {
			return result, nil
		}
	}
}
