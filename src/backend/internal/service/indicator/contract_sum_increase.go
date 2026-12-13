package indicator

import (
	"context"
	"fmt"

	"golang.org/x/sync/errgroup"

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

	var (
		contracts []contract.Contract
		enriched  analysis.ContractDiff
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		var contractsErr error
		contracts, contractsErr = s.chains.ContractsByRootID(gctx, rootContractID)
		if contractsErr != nil {
			return fmt.Errorf("get contracts for root %d: %w", rootContractID, contractsErr)
		}
		return nil
	})
	g.Go(func() error {
		var enrichErr error
		enriched, enrichErr = s.EnrichSingleContractDiff(gctx, *contractDiff)
		if enrichErr != nil {
			return fmt.Errorf("enrich contract diff for root %d: %w", rootContractID, enrichErr)
		}
		return nil
	})
	if err = g.Wait(); err != nil {
		return nil, nil, err
	}
	return &enriched, contracts, nil
}

// EnrichSingleContractDiff fills the companies of one chain.
func (s *ContractSumIncrease) EnrichSingleContractDiff(
	ctx context.Context,
	contractDiff analysis.ContractDiff,
) (analysis.ContractDiff, error) {
	enriched := contractDiff
	g, gctx := errgroup.WithContext(ctx)
	if contractDiff.SupplierBIN != "" {
		g.Go(func() error {
			supplier, err := s.companies.GetCompanyByBIN(gctx, contractDiff.SupplierBIN)
			if err != nil {
				return fmt.Errorf("get supplier %s: %w", contractDiff.SupplierBIN, err)
			}
			if supplier != nil {
				enriched.Supplier = *supplier
			} else {
				enriched.Supplier = company.Company{BIN: contractDiff.SupplierBIN}
			}
			return nil
		})
	}
	if contractDiff.CustomerBIN != "" {
		g.Go(func() error {
			customer, err := s.companies.GetCompanyByBIN(gctx, contractDiff.CustomerBIN)
			if err != nil {
				return fmt.Errorf("get customer %s: %w", contractDiff.CustomerBIN, err)
			}
			if customer != nil {
				enriched.Customer = *customer
			} else {
				enriched.Customer = company.Company{BIN: contractDiff.CustomerBIN}
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return contractDiff, err
	}
	return enriched, nil
}
