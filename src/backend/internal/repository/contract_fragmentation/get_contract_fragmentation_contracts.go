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

	rows, err := r.queries.ListContractFragmentationContracts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("query contract fragmentation contracts: %w", err)
	}

	contractsByID := make(map[int64][]analysis.ContractFragmentationContract)
	for _, row := range rows {
		var contracts []analysis.ContractFragmentationContract
		if unmarshalErr := json.Unmarshal(row.Contracts, &contracts); unmarshalErr != nil {
			return nil, fmt.Errorf("unmarshal contract list: %w", unmarshalErr)
		}

		contractsByID[row.ID] = contracts
	}

	return contractsByID, nil
}
