// Package partnershipintensity declares the partnership-intensity indicator:
// customer-supplier pairs in which most contracts of one side in a year are
// with the other.
package partnershipintensity

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

//go:embed step.sql
var stepSQL string

const (
	createPairs = "CREATE OR REPLACE TABLE ${build}.partnership_intensity" +
		" ENGINE = MergeTree ORDER BY (customer_bin, supplier_bin, year) EMPTY AS\n"
	insertPairs = "INSERT INTO ${build}.partnership_intensity\n"
	listYears   = "SELECT arraySort(groupUniqArray(fin_year)) FROM ${build}.contracts"
)

// run computes the pairs one financial year at a time. The table is replaced
// first, so a retried step starts from nothing.
func run(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64) error {
	statements := chdb.SplitStatements(stepSQL)
	if len(statements) != 2 {
		return fmt.Errorf("step.sql has %d statements, want the pairs query and the contract list", len(statements))
	}
	pairsOfYear, contractList := statements[0], statements[1]
	bind := func(year uint16) []any {
		return []any{
			clickhouse.Named("threshold", params["threshold"]),
			clickhouse.Named("min_count", params["min_count"]),
			clickhouse.Named("year", year),
		}
	}

	if err := db.Exec(ctx, db.Render(createPairs+pairsOfYear, buildID), bind(0)...); err != nil {
		return fmt.Errorf("create pairs table: %w", err)
	}
	var years []uint16
	if err := db.QueryRow(ctx, db.Render(listYears, buildID)).Scan(&years); err != nil {
		return fmt.Errorf("list financial years: %w", err)
	}
	for _, year := range years {
		if err := db.Exec(ctx, db.Render(insertPairs+pairsOfYear, buildID), bind(year)...); err != nil {
			return fmt.Errorf("pairs of %d: %w", year, err)
		}
	}
	if err := db.Exec(ctx, db.Render(contractList, buildID)); err != nil {
		return fmt.Errorf("contract list: %w", err)
	}
	return nil
}

// Module is the partnership-intensity indicator.
var Module = module.Module{
	Name:   "partnership_intensity",
	Params: []string{"threshold", "min_count"},
	Run:    run,
	Tables: []module.Table{
		{
			Name: "partnership_intensity",
			// The most frequent region of the pair's contracts; a pair can
			// have contracts in other regions too.
			Region:   "region_id",
			Key:      []string{"customer_bin", "supplier_bin", "year"},
			UniqueID: "id",
			Columns: []module.Column{
				{Name: "id", Kind: module.Integer},
				{Name: "missing_bins", Kind: module.Flag},
				{Name: "customer_bin", Kind: module.Text},
				{Name: "customer_name", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "supplier_name", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
				{Name: "count", Kind: module.Integer},
				{Name: "customer_percentage", Kind: module.Number},
				{Name: "supplier_percentage", Kind: module.Number},
				{Name: "customer_total", Kind: module.Integer},
				{Name: "supplier_total", Kind: module.Integer},
				{Name: "region_id", Kind: module.Integer},
			},
		},
		{
			Name:   "partnership_intensity_contracts",
			Region: "region_id",
			Key:    []string{"customer_bin", "supplier_bin", "year", "id"},
			Columns: []module.Column{
				{Name: "customer_bin", Kind: module.Text},
				{Name: "supplier_bin", Kind: module.Text},
				{Name: "year", Kind: module.Integer},
				{Name: "id", Kind: module.Integer},
				{Name: "counted", Kind: module.Flag},
				{Name: "contract_sum", Kind: module.Number},
				{Name: "fakt_sum", Kind: module.Number},
				{Name: "root_id", Kind: module.Integer},
				{Name: "parent_id", Kind: module.Integer},
				{Name: "crdate", Kind: module.Time},
				{Name: "last_update_date", Kind: module.Time},
				{Name: "fakt_trade_name", Kind: module.Text},
				{Name: "region_id", Kind: module.Integer},
			},
		},
	},
}
