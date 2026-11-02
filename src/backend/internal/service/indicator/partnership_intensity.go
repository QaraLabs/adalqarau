package indicator

import (
	"context"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

// PartnershipIntensityKeys are the cache keys of partnership intensity. Its
// filter values are not cached.
var PartnershipIntensityKeys = Keys{List: "partnership_intensity:get:v2"}

// PartnershipIntensityRepository reads the pairs and the contracts of a pair.
type PartnershipIntensityRepository interface {
	Repository[analysis.CustomerSupplierPair]
	GetPartnershipContracts(context.Context, string, string, int32, []int32, int32, int32) ([]contract.Contract, int64, error)
}

// PartnershipIntensity is the indicator with the contracts of a pair.
type PartnershipIntensity struct {
	*Service[analysis.CustomerSupplierPair]
	contracts PartnershipIntensityRepository
}

// NewPartnershipIntensity returns the partnership-intensity indicator. The
// repository lists shares between 0 and 1; the service shows percent, in the
// same step that attaches companies, so a cached page is scaled only once.
func NewPartnershipIntensity(
	repository PartnershipIntensityRepository,
	companies CompanyRepository,
	cache *cache.Cache,
) *PartnershipIntensity {
	attach := attachCompanies(companies, binOnly, func(row *analysis.CustomerSupplierPair) []party {
		return []party{{row.CustomerBIN, &row.Customer}, {row.SupplierBIN, &row.Supplier}}
	})
	return &PartnershipIntensity{
		Service: New[analysis.CustomerSupplierPair](repository, cache, Spec[analysis.CustomerSupplierPair]{
			Name: "partnership_intensity",
			Keys: PartnershipIntensityKeys,
			Enrich: func(ctx context.Context, pairs []analysis.CustomerSupplierPair) ([]analysis.CustomerSupplierPair, error) {
				pairs, err := attach(ctx, pairs)
				if err != nil {
					return nil, err
				}
				for position := range pairs {
					pairs[position].CustomerPercentage *= 100
					pairs[position].SupplierPercentage *= 100
				}
				return pairs, nil
			},
		}),
		contracts: repository,
	}
}

// GetPartnershipContracts returns one page of the contracts of a pair in a
// year, with their number.
func (s *PartnershipIntensity) GetPartnershipContracts(
	ctx context.Context,
	customerBIN, supplierBIN string,
	year int32,
	regions []int32,
	limit, offset int32,
) ([]contract.Contract, int64, error) {
	return s.contracts.GetPartnershipContracts(ctx, customerBIN, supplierBIN, year, regions, limit, offset)
}
