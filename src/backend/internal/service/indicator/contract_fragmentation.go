package indicator

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/serviceconfig"
)

// ContractFragmentationRepository reads the groups and their contracts.
type ContractFragmentationRepository interface {
	Repository[analysis.ContractFragmentation]
	Contracts(context.Context, []int64, float64, float64) (map[int64][]analysis.ContractFragmentationContract, error)
}

// NewContractFragmentation returns the contract-fragmentation indicator. It
// declares no cache keys: its reads are not cached. Each group of a list
// carries its contracts.
func NewContractFragmentation(
	repository ContractFragmentationRepository,
	companies CompanyRepository,
) *Service[analysis.ContractFragmentation] {
	attach := attachCompanies(companies, binOnly, func(row *analysis.ContractFragmentation) []party {
		return []party{{row.CustomerBIN, &row.Customer}, {row.SupplierBIN, &row.Supplier}}
	})
	return New[analysis.ContractFragmentation](repository, nil, Spec[analysis.ContractFragmentation]{
		Name: "contract_fragmentation",
		Enrich: func(ctx context.Context, groups []analysis.ContractFragmentation) ([]analysis.ContractFragmentation, error) {
			groups, err := attach(ctx, groups)
			if err != nil {
				return nil, err
			}
			if len(groups) == 0 {
				return groups, nil
			}
			ids := make([]int64, 0, len(groups))
			for _, group := range groups {
				ids = append(ids, group.ID)
			}
			contracts, err := repository.Contracts(
				ctx, ids,
				serviceconfig.DefaultContractFragmentationMinSum,
				serviceconfig.DefaultContractFragmentationMaxSum,
			)
			if err != nil {
				return nil, fmt.Errorf("group contracts: %w", err)
			}
			for position := range groups {
				groups[position].Contracts = contracts[groups[position].ID]
			}
			return groups, nil
		},
	})
}
