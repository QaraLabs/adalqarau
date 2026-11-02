package suspiciouscontracts

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
)

// Statements of the step, in the order run executes them.
var (
	//go:embed sql/signals.sql
	signalsSQL string
	//go:embed sql/compositions.sql
	compositionsSQL string
	//go:embed sql/pairs.sql
	pairsOfYearSQL string
	//go:embed sql/inputs.sql
	inputsOfYearSQL string
	//go:embed sql/publish.sql
	publishSQL string
	//go:embed sql/score.sql
	scoreSQL string
)

const (
	createPairs = "CREATE OR REPLACE TABLE ${build}.suspicious_contracts_pairs" +
		" ENGINE = MergeTree ORDER BY (customer_bin, supplier_bin, fin_year) EMPTY AS\n"
	insertPairs  = "INSERT INTO ${build}.suspicious_contracts_pairs\n"
	createInputs = "CREATE OR REPLACE TABLE ${build}.suspicious_contracts_inputs" +
		" ENGINE = MergeTree ORDER BY id EMPTY AS\n"
	insertInputs = "INSERT INTO ${build}.suspicious_contracts_inputs\n"
	listYears    = "SELECT arraySort(groupUniqArray(fin_year)) FROM ${build}.contracts"
)

// run computes the score. What a contract's score reads beyond the signals
// lies within its financial year, so the pairs and the inputs are computed
// one year at a time to stay inside the memory budget. Both tables are
// replaced first, so a retried step starts from nothing.
func run(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64) error {
	exec := func(what, statement string, args ...any) error {
		if err := db.Exec(ctx, db.Render(statement, buildID), args...); err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}
		return nil
	}
	ofYear := func(year uint16) any { return clickhouse.Named("year", year) }

	if err := exec("signals", signalsSQL); err != nil {
		return err
	}
	if err := exec("compositions", compositionsSQL); err != nil {
		return err
	}
	if err := exec("create pairs table", createPairs+pairsOfYearSQL, ofYear(0)); err != nil {
		return err
	}
	if err := exec("create inputs table", createInputs+inputsOfYearSQL, ofYear(0)); err != nil {
		return err
	}

	var years []uint16
	if err := db.QueryRow(ctx, db.Render(listYears, buildID)).Scan(&years); err != nil {
		return fmt.Errorf("list financial years: %w", err)
	}
	for _, year := range years {
		if err := exec(fmt.Sprintf("pairs of %d", year), insertPairs+pairsOfYearSQL, ofYear(year)); err != nil {
			return err
		}
		if err := exec(fmt.Sprintf("inputs of %d", year), insertInputs+inputsOfYearSQL, ofYear(year)); err != nil {
			return err
		}
	}

	args := make([]any, 0, len(params))
	for name, value := range params {
		args = append(args, clickhouse.Named(name, value))
	}
	return exec("score", scoreSQL, args...)
}
