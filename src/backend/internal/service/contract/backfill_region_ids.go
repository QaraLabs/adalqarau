package contract

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/common"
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

func (s *Service) BackfillContractRegionIDs(
	ctx context.Context,
	batchSize int,
) (RegionBackfillResult, error) {
	const op = "contract.Service.BackfillContractRegionIDs"

	if batchSize <= 0 {
		batchSize = DefaultRegionBackfillBatchSize
	}

	regionRows, err := s.queries.ListRegions(ctx)
	if err != nil {
		return RegionBackfillResult{}, fmt.Errorf("%s: get regions: %w", op, err)
	}
	regions := make([]common.Region, 0, len(regionRows))
	for _, row := range regionRows {
		regions = append(regions, common.Region{
			RegionID: row.RegionID,
			Values:   row.Values,
		})
	}
	regionMap := s.buildSaveContractRegionMap(regions)

	var result RegionBackfillResult
	var afterID int64
	for {
		candidates, getErr := s.listContractsWithoutRegion(ctx, afterID, batchSize)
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

		updated, updateErr := s.updateContractRegionIDs(ctx, updates)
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

func (s *Service) listContractsWithoutRegion(
	ctx context.Context,
	afterID int64,
	limit int,
) ([]contractmodel.RegionBackfillCandidate, error) {
	rows, err := s.queries.ListContractsWithoutRegion(
		ctx,
		db.ListContractsWithoutRegionParams{
			AfterID:    afterID,
			LimitCount: int32(limit),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list contracts without region: %w", err)
	}

	candidates := make([]contractmodel.RegionBackfillCandidate, 0, len(rows))
	for _, row := range rows {
		candidates = append(candidates, contractmodel.RegionBackfillCandidate{
			ID:                   row.ID,
			CustomerLegalAddress: row.CustomerLegalAddress,
		})
	}
	return candidates, nil
}

func (s *Service) updateContractRegionIDs(
	ctx context.Context,
	regionIDsByContractID map[int64]int32,
) (int64, error) {
	if len(regionIDsByContractID) == 0 {
		return 0, nil
	}

	contractIDs := make([]int64, 0, len(regionIDsByContractID))
	regionIDs := make([]int32, 0, len(regionIDsByContractID))
	for contractID, regionID := range regionIDsByContractID {
		contractIDs = append(contractIDs, contractID)
		regionIDs = append(regionIDs, regionID)
	}

	rows, err := s.queries.UpdateContractRegionIDs(
		ctx,
		db.UpdateContractRegionIDsParams{
			ContractIds: contractIDs,
			RegionIds:   regionIDs,
		},
	)
	if err != nil {
		return 0, fmt.Errorf("update contract region ids: %w", err)
	}
	return rows, nil
}
