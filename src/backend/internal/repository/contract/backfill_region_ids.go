package contract

import (
	"context"
	"fmt"

	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
)

func (r *Repository) GetContractsWithoutRegion(
	ctx context.Context,
	afterID int64,
	limit int,
) ([]contractmodel.RegionBackfillCandidate, error) {
	const op = "contract.Repository.GetContractsWithoutRegion"

	rows, err := r.pool.Query(
		ctx,
		`
			SELECT id, customer_legal_address
			FROM contracts
			WHERE region_id = 0 AND id > $1
			ORDER BY id
			LIMIT $2
		`,
		afterID,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: query contracts without region: %w", op, err)
	}
	defer rows.Close()

	candidates := make([]contractmodel.RegionBackfillCandidate, 0, limit)
	for rows.Next() {
		var candidate contractmodel.RegionBackfillCandidate
		if err = rows.Scan(&candidate.ID, &candidate.CustomerLegalAddress); err != nil {
			return nil, fmt.Errorf("%s: scan contract region backfill candidate: %w", op, err)
		}
		candidates = append(candidates, candidate)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate contract region backfill candidates: %w", op, err)
	}

	return candidates, nil
}

func (r *Repository) UpdateContractRegionIDs(
	ctx context.Context,
	regionIDsByContractID map[int64]int32,
) (int64, error) {
	const op = "contract.Repository.UpdateContractRegionIDs"

	if len(regionIDsByContractID) == 0 {
		return 0, nil
	}

	contractIDs := make([]int64, 0, len(regionIDsByContractID))
	regionIDs := make([]int32, 0, len(regionIDsByContractID))
	for contractID, regionID := range regionIDsByContractID {
		contractIDs = append(contractIDs, contractID)
		regionIDs = append(regionIDs, regionID)
	}

	tag, err := r.pool.Exec(
		ctx,
		`
			UPDATE contracts AS c
			SET region_id = updates.region_id
			FROM (
				SELECT unnest($1::bigint[]) AS id, unnest($2::int[]) AS region_id
			) AS updates
			WHERE c.id = updates.id AND c.region_id = 0
		`,
		contractIDs,
		regionIDs,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: update contract region ids: %w", op, err)
	}

	return tag.RowsAffected(), nil
}
