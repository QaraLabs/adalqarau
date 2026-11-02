package indicator

import (
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/analysis"
	"github.com/QaraLabs/adalqarau/src/backend/internal/service/cache"
)

// MinimalDumpingKeys are the cache keys of minimal dumping.
var MinimalDumpingKeys = Keys{
	List:         "minimal_dumping:get:v2",
	Years:        "minimal_dumping:available_years",
	TradeMethods: "minimal_dumping:available_trade_methods",
}

// SuperDumpingKeys are the cache keys of super dumping.
var SuperDumpingKeys = Keys{
	List:         "super_dumping:get:v2",
	Years:        "super_dumping:available_years",
	TradeMethods: "super_dumping:available_trade_methods",
}

// AcceleratedPaymentsKeys are the cache keys of accelerated payments.
var AcceleratedPaymentsKeys = Keys{
	List:         "accelerated_payments:get:v2",
	Years:        "accelerated_payments:available_years",
	TradeMethods: "accelerated_payments:available_trade_methods",
}

// NewMinimalDumping returns the minimal-dumping indicator. Its rows carry the
// names stored with the indicator, which an unregistered company keeps.
func NewMinimalDumping(
	repository Repository[analysis.MinimalDumpingContract],
	companies CompanyRepository,
	cache *cache.Cache,
) *Service[analysis.MinimalDumpingContract] {
	return New(repository, cache, Spec[analysis.MinimalDumpingContract]{
		Name: "minimal_dumping",
		Keys: MinimalDumpingKeys,
		Enrich: attachCompanies(companies, keepRow, func(row *analysis.MinimalDumpingContract) []party {
			return []party{{row.CustomerBIN, &row.Customer}, {row.SupplierBIN, &row.Supplier}}
		}),
	})
}

// NewSuperDumping returns the super-dumping indicator.
func NewSuperDumping(
	repository Repository[analysis.DumpingContract],
	companies CompanyRepository,
	cache *cache.Cache,
) *Service[analysis.DumpingContract] {
	return New(repository, cache, Spec[analysis.DumpingContract]{
		Name: "super_dumping",
		Keys: SuperDumpingKeys,
		Enrich: attachCompanies(companies, keepRow, func(row *analysis.DumpingContract) []party {
			return []party{{row.CustomerBIN, &row.Customer}, {row.SupplierBIN, &row.Supplier}}
		}),
	})
}

// NewAcceleratedPayments returns the accelerated-payments indicator.
func NewAcceleratedPayments(
	repository Repository[analysis.ProblematicContract],
	companies CompanyRepository,
	cache *cache.Cache,
) *Service[analysis.ProblematicContract] {
	return New(repository, cache, Spec[analysis.ProblematicContract]{
		Name: "accelerated_payments",
		Keys: AcceleratedPaymentsKeys,
		Enrich: attachCompanies(companies, binOnly, func(row *analysis.ProblematicContract) []party {
			return []party{{row.CustomerBIN, &row.Customer}, {row.SupplierBIN, &row.Supplier}}
		}),
	})
}
