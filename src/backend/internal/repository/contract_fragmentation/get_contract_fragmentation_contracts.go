package contract_fragmentation

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
)

func (r *Repository) GetContractFragmentationContracts(
	ctx context.Context,
	ids []int64,
	minSum float64,
	maxSum float64,
) (map[int64][]analysis.ContractFragmentationContract, error) {
	if len(ids) == 0 {
		return map[int64][]analysis.ContractFragmentationContract{}, nil
	}

	_ = minSum
	_ = maxSum

	const query = `
		SELECT
			id,
			COALESCE(contracts, '[]'::jsonb) AS contracts
		FROM indicators.contract_fragmentation
		WHERE id = ANY($1)
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query, ids)
	if err != nil {
		return nil, fmt.Errorf("query contract fragmentation contracts: %w", err)
	}
	defer rows.Close()

	contractsByID := make(map[int64][]analysis.ContractFragmentationContract)
	for rows.Next() {
		var (
			indicatorID  int64
			contractsRaw []byte
		)

		if scanErr := rows.Scan(
			&indicatorID,
			&contractsRaw,
		); scanErr != nil {
			return nil, fmt.Errorf("scan contract fragmentation contracts: %w", scanErr)
		}

		var contracts []analysis.ContractFragmentationContract
		if unmarshalErr := json.Unmarshal(contractsRaw, &contracts); unmarshalErr != nil {
			return nil, fmt.Errorf("unmarshal contract list: %w", unmarshalErr)
		}

		contractsByID[indicatorID] = contracts
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate contract fragmentation contracts: %w", err)
	}

	return contractsByID, nil
}
