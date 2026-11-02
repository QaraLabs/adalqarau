package indicator

import (
	"context"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

// ContractSumIncreaseKeys are the cache keys of contract sum increases.
var ContractSumIncreaseKeys = Keys{
	List:         "contract_sum_increase:get_diffs:v2",
	Years:        "contract_sum_increase:available_years",
	TradeMethods: "contract_sum_increase:available_trade_methods",
}

// ContractSumIncreaseRepository reads the indicator and the amendment chain of
// one original contract.
type ContractSumIncreaseRepository interface {
	Repository[analysis.ContractDiff]
	GetByRootID(context.Context, int64) (*analysis.ContractDiff, error)
	ContractsByRootID(context.Context, int64) ([]contract.Contract, error)
}

// ContractSumIncrease is the indicator with its chain view.
type ContractSumIncrease struct {
	*Service[analysis.ContractDiff]
	chains    ContractSumIncreaseRepository
	companies CompanyRepository
}

// NewContractSumIncrease returns the contract-sum-increase indicator.
func NewContractSumIncrease(
	repository ContractSumIncreaseRepository,
	companies CompanyRepository,
	cache *cache.Cache,
) *ContractSumIncrease {
	return &ContractSumIncrease{
		Service: New[analysis.ContractDiff](repository, cache, Spec[analysis.ContractDiff]{
			Name: "contract_sum_increase",
			Keys: ContractSumIncreaseKeys,
			Enrich: attachCompanies(companies, binOnly, func(row *analysis.ContractDiff) []party {
				return []party{{row.CustomerBIN, &row.Customer}, {row.SupplierBIN, &row.Supplier}}
			}),
		}),
		chains:    repository,
		companies: companies,
	}
}

// GetContractDiffsByRootContractID returns the chain of one original contract
// and its contracts, or nil when the contract has no chain.
func (s *ContractSumIncrease) GetContractDiffsByRootContractID(
	ctx context.Context,
	rootContractID int64,
) (*analysis.ContractDiff, []contract.Contract, error) {
	contractDiff, err := s.chains.GetByRootID(ctx, rootContractID)
	if err != nil {
		return nil, nil, fmt.Errorf("get contract diff for root %d: %w", rootContractID, err)
	}
	if contractDiff == nil {
		return nil, nil, nil
	}

	contracts, err := s.chains.ContractsByRootID(ctx, rootContractID)
	if err != nil {
		return nil, nil, fmt.Errorf("get contracts for root %d: %w", rootContractID, err)
	}

	enriched, err := s.EnrichSingleContractDiff(ctx, *contractDiff)
	if err != nil {
		return nil, nil, fmt.Errorf("enrich contract diff for root %d: %w", rootContractID, err)
	}
	return &enriched, contracts, nil
}

// EnrichSingleContractDiff fills the companies of one chain.
func (s *ContractSumIncrease) EnrichSingleContractDiff(
	ctx context.Context,
	contractDiff analysis.ContractDiff,
) (analysis.ContractDiff, error) {
	enriched := contractDiff
	if contractDiff.SupplierBIN != "" {
		supplier, err := s.companies.GetCompanyByBIN(ctx, contractDiff.SupplierBIN)
		if err != nil {
			return contractDiff, fmt.Errorf("get supplier %s: %w", contractDiff.SupplierBIN, err)
		}
		if supplier != nil {
			enriched.Supplier = *supplier
		} else {
			enriched.Supplier = company.Company{BIN: contractDiff.SupplierBIN}
		}
	}

	if contractDiff.CustomerBIN != "" {
		customer, err := s.companies.GetCompanyByBIN(ctx, contractDiff.CustomerBIN)
		if err != nil {
			return contractDiff, fmt.Errorf("get customer %s: %w", contractDiff.CustomerBIN, err)
		}
		if customer != nil {
			enriched.Customer = *customer
		} else {
			enriched.Customer = company.Company{BIN: contractDiff.CustomerBIN}
		}
	}
	return enriched, nil
}
