// Package partnershipbytrademethod declares how many customer-supplier pairs
// trade through each trade method in each financial year.
//
// PostgreSQL takes the pairs from the partnership-intensity table, but every
// pair of that table, not only the reported ones, and that set follows from
// the contracts alone. The module therefore reads contracts and does not need
// the partnership_intensity module, whose table holds reported pairs only.
package partnershipbytrademethod

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/yearly"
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

// Module is the projection of pairs by trade method.
//
// The table is national: it has no region, and PostgreSQL shows it to every
// caller.
var Module = module.Module{
	Name:   "partnership_by_trade_method",
	Params: []string{yearly.ParamMinYear, yearly.ParamMaxYear},
	Run:    run,
	Tables: []module.Table{
		{
			Name:     "partnership_by_trade_method",
			National: true,
			Key:      []string{"trade_method", "fin_year"},
			Columns: []module.Column{
				{Name: "trade_method", Kind: module.Text},
				{Name: "trade_method_kk", Kind: module.Text},
				{Name: "fin_year", Kind: module.Integer},
				{Name: "pair_count", Kind: module.Integer},
			},
		},
	},
}
