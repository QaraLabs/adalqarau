// Package marketstats declares the market statistics of the overview: per
// financial year, how many contracts, suppliers, customers, and pairs there
// are, how many contracts reach the sum threshold or are direct, and how many
// planned items reach the price threshold, for the country and each region.
//
// Both tables come from one module because they share the planned-item count,
// the only part that joins two fact tables.
package marketstats

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/yearly"
)

// Parameters of the step.
const (
	// ParamSumThreshold is the contract or actual sum from which a contract
	// counts as large.
	ParamSumThreshold = "indicator_sum_threshold"
	// ParamItemPrice is the unit price from which a planned item counts.
	ParamItemPrice = "anomalous_price_min_price"
)

var (
	//go:embed sql/prepare.sql
	prepareSQL string
	//go:embed sql/year.sql
	yearSQL string
)

func run(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64) error {
	step, err := yearly.New(db, buildID, params)
	if err != nil {
		return err
	}
	if err = step.Exec(ctx, prepareSQL); err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	return step.EachYear(ctx, yearSQL)
}

// Module is the market statistics projection.
//
// Both tables are national. The overview shows the country's statistics to
// everyone, and the regional trends of any region to anyone who opens that
// region, whatever regions they are assigned: PostgreSQL applies no region
// restriction to either read.
var Module = module.Module{
	Name:   "market_stats",
	Params: []string{ParamSumThreshold, ParamItemPrice, yearly.ParamMinYear, yearly.ParamMaxYear},
	Run:    run,
	Tables: []module.Table{
		{
			Name:     "market_stats",
			National: true,
			Key:      []string{"fin_year"},
			Columns: []module.Column{
				{Name: "fin_year", Kind: module.Integer},
				{Name: "contract_count", Kind: module.Integer},
				{Name: "unique_suppliers", Kind: module.Integer},
				{Name: "unique_customers", Kind: module.Integer},
				{Name: "contracts_10m_count", Kind: module.Integer},
				{Name: "direct_contracts_count", Kind: module.Integer},
				{Name: "items_100k_count", Kind: module.Integer},
				{Name: "unique_pairs_count", Kind: module.Integer},
			},
		},
		{
			Name: "regional_trends",
			// Rows are per region, but every caller may read every region,
			// as in PostgreSQL; region_id is a filter, not a scope.
			National: true,
			Key:      []string{"region_id", "fin_year"},
			Columns: []module.Column{
				{Name: "region_id", Kind: module.Integer},
				{Name: "fin_year", Kind: module.Integer},
				{Name: "contracts_count", Kind: module.Integer},
				{Name: "contracts_10m_count", Kind: module.Integer},
				{Name: "direct_contracts_count", Kind: module.Integer},
				{Name: "items_100k_count", Kind: module.Integer},
				{Name: "unique_pairs_count", Kind: module.Integer},
			},
		},
	},
}
