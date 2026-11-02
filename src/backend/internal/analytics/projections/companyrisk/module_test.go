package companyrisk_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/companyrisk"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

var almaty = func() *time.Location {
	zone, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		panic(err)
	}
	return zone
}()

// asOf is when the fixture build runs: a morning in October in Kazakhstan.
var asOf = time.Date(2026, 10, 14, 9, 0, 0, 0, almaty)

func month(year int, m time.Month) time.Time { return time.Date(year, m, 1, 0, 0, 0, 0, almaty) }

// scoredTable stands in for the table of the suspicious_contracts module,
// with the columns the projection reads, so a test sets scores directly.
const scoredTable = `CREATE TABLE ${build}.suspicious_contracts (
    id Int64, customer_bin String, supplier_bin String, year UInt16, region_id UInt16,
    score Int32, risk_level String, algorithm_version Int32
) ENGINE = MergeTree ORDER BY id`

// scene collects contracts, the scores of the build, and earlier history.
type scene struct {
	fixtures modtest.Fixtures
	inserts  []insert
}

type insert struct {
	statement string
	args      []any
}

// contract adds a contract between a customer and a supplier.
func (s *scene) contract(id int64, year, region int32, customer, supplier string) {
	at := timestamppb.New(time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC))
	s.fixtures.Contracts = append(s.fixtures.Contracts, &analyticsv1.ContractSnapshot{Contract: &analyticsv1.Contract{
		Id: id, RootId: id, Crdate: at, LastUpdateDate: at, ContractSum: 1_000_000,
		FinYear: year, RegionId: region, RefContractStatusId: 190,
		CustomerBin: customer, SupplierBin: supplier,
	}})
}

// score gives a contract a score in this build, of algorithm version 2.
func (s *scene) score(id int64, score int32, level string) {
	s.inserts = append(s.inserts, insert{
		statement: `INSERT INTO ${build}.suspicious_contracts
			SELECT id, customer_bin, supplier_bin, fin_year, region_id, @score, @level, 2
			FROM ${build}.contracts WHERE id = @id`,
		args: []any{clickhouse.Named("id", id), clickhouse.Named("score", score), clickhouse.Named("level", level)},
	})
}

// recorded adds a row to the score history, as an earlier build published it.
func (s *scene) recorded(id int64, at time.Time, score int32, level string, version int32) {
	s.inserts = append(s.inserts, insert{
		statement: `INSERT INTO ${base}.suspicious_contract_score_history
			SELECT @id, @at, 'earlier', 7, @score, @level, @version`,
		args: []any{
			clickhouse.Named("id", id), clickhouse.Named("at", at.UTC()), clickhouse.Named("score", score),
			clickhouse.Named("level", level), clickhouse.Named("version", version),
		},
	})
}

type tables map[string][]map[string]any

func (s *scene) compute(t *testing.T) tables {
	t.Helper()
	built := modtest.Run(t, s.fixtures)
	ctx := context.Background()
	if err := built.DB.Exec(ctx, built.DB.Render(scoredTable, built.BuildID)); err != nil {
		t.Fatalf("create scores: %v", err)
	}
	for _, row := range s.inserts {
		if err := built.DB.Exec(ctx, built.DB.Render(row.statement, built.BuildID), row.args...); err != nil {
			t.Fatalf("insert %q: %v", row.statement, err)
		}
	}
	params := map[string]float64{companyrisk.ParamAsOf: float64(asOf.Unix())}
	if _, err := companyrisk.Module.Compute(ctx, built.DB, built.BuildID, params); err != nil {
		t.Fatalf("compute: %v", err)
	}
	got := tables{}
	for _, table := range companyrisk.Module.Tables {
		got[table.Name] = built.Rows(t, table)
	}
	return got
}

// row returns the one row of a table whose columns have the given values.
func (g tables) row(t *testing.T, table string, key map[string]any) map[string]any {
	t.Helper()
	found := g.rows(table, key)
	if len(found) != 1 {
		t.Fatalf("%s: %d rows with %v, want 1; table: %v", table, len(found), key, g[table])
	}
	return found[0]
}

func (g tables) rows(table string, key map[string]any) []map[string]any {
	var found []map[string]any
next:
	for _, row := range g[table] {
		for column, value := range key {
			if at, isTime := value.(time.Time); isTime {
				if got, _ := row[column].(time.Time); !got.Equal(at) {
					continue next
				}
				continue
			}
			if fmt.Sprint(row[column]) != fmt.Sprint(value) {
				continue next
			}
		}
		found = append(found, row)
	}
	return found
}

func check(t *testing.T, row map[string]any, want map[string]int64) {
	t.Helper()
	for column, value := range want {
		if got, _ := row[column].(int64); got != value {
			t.Errorf("%s = %v, want %d; row %v", column, row[column], value, row)
		}
	}
}

func TestRiskIsMeanAndMaximumWeightedSixToFourRoundedHalfUp(t *testing.T) {
	var s scene
	// Six contracts with scores adding up to 125 and a maximum of 25:
	// 125 / 6 * 0.6 + 25 * 0.4 is exactly 22.5. PostgreSQL computes the mean
	// to 16 decimals, gets 22.4999..., and rounds it down to 22.
	for i, score := range []int32{25, 20, 20, 20, 20, 20} {
		id := int64(i + 1)
		s.contract(id, 2025, 7, "C", fmt.Sprintf("S%d", id))
		s.score(id, score, "low")
	}
	got := s.compute(t)

	check(t, got.row(t, "company_risk", map[string]any{"bin": "C", "year": 0}), map[string]int64{
		"risk_score": 23, "suspicious_contracts_count": 6, "low_risk_contracts_count": 6,
	})
	check(t, got.row(t, "company_regional_risk", map[string]any{"bin": "C", "year": 2025, "region_id": 7}), map[string]int64{
		"risk_score": 23, "score_sum": 125, "score_max": 25, "contracts_count": 6, "low_count": 6,
	})
	// A supplier with one contract has that contract's score.
	check(t, got.row(t, "company_risk", map[string]any{"bin": "S1", "year": 2025}), map[string]int64{"risk_score": 25})
}

func TestCompanyCountsOncePerContractAndLevelsAreCountedApart(t *testing.T) {
	var s scene
	s.contract(1, 2025, 7, "A", "A")
	s.score(1, 90, "high")
	s.contract(2, 2025, 7, "A", "")
	s.score(2, 70, "medium")
	s.contract(3, 2025, 7, "A", "B")
	s.score(3, 10, "low")
	// An unknown level carries a placeholder score and is left out.
	s.contract(4, 2025, 7, "A", "B")
	s.score(4, 100, "unknown")
	got := s.compute(t)

	check(t, got.row(t, "company_risk", map[string]any{"bin": "A", "year": 0}), map[string]int64{
		"suspicious_contracts_count": 3, "high_risk_contracts_count": 1,
		"medium_risk_contracts_count": 1, "low_risk_contracts_count": 1,
		// (90 + 70 + 10) / 3 * 0.6 + 90 * 0.4 = 70
		"risk_score": 70,
	})
	check(t, got.row(t, "company_risk", map[string]any{"bin": "B", "year": 0}), map[string]int64{
		"suspicious_contracts_count": 1, "risk_score": 10,
	})
	if rows := got.rows("company_risk", map[string]any{"bin": ""}); len(rows) != 0 {
		t.Errorf("an empty BIN has rows: %v", rows)
	}
}

func TestYearZeroCoversEveryFinancialYear(t *testing.T) {
	var s scene
	s.contract(1, 2024, 7, "A", "B")
	s.score(1, 40, "low")
	s.contract(2, 2025, 9, "A", "B")
	s.score(2, 60, "medium")
	// A contract without a financial year counts only under all years.
	s.contract(3, 0, 9, "A", "B")
	s.score(3, 20, "low")
	got := s.compute(t)

	if n := len(got.rows("company_risk", map[string]any{"bin": "A"})); n != 3 {
		t.Errorf("company_risk has %d rows of A, want years 2024, 2025, and 0", n)
	}
	// 2024 in region 7, 2025 in region 9, and year 0 in both.
	if n := len(got.rows("company_regional_risk", map[string]any{"bin": "A"})); n != 4 {
		t.Errorf("company_regional_risk has %d rows of A, want 4", n)
	}
	check(t, got.row(t, "company_risk", map[string]any{"bin": "A", "year": 2024}), map[string]int64{
		"suspicious_contracts_count": 1, "risk_score": 40,
	})
	// (40 + 60 + 20) / 3 * 0.6 + 60 * 0.4 = 48
	check(t, got.row(t, "company_risk", map[string]any{"bin": "A", "year": 0}), map[string]int64{
		"suspicious_contracts_count": 3, "risk_score": 48, "medium_risk_contracts_count": 1,
	})
	// Per region, year 0 adds the contract without a year to region 9.
	check(t, got.row(t, "company_regional_risk", map[string]any{"bin": "A", "year": 0, "region_id": 9}), map[string]int64{
		"contracts_count": 2, "score_sum": 80, "score_max": 60, "risk_score": 48,
	})
	check(t, got.row(t, "company_regional_risk", map[string]any{"bin": "A", "year": 0, "region_id": 7}), map[string]int64{
		"contracts_count": 1, "score_sum": 40, "risk_score": 40,
	})
}

func TestTrendTakesEachMonthsLatestScoreAndEndsWithTheBuild(t *testing.T) {
	var s scene
	s.contract(1, 2025, 7, "A", "B")
	s.recorded(1, time.Date(2026, 8, 5, 12, 0, 0, 0, almaty), 10, "low", 2)
	s.recorded(1, time.Date(2026, 8, 20, 12, 0, 0, 0, almaty), 30, "low", 2)
	s.recorded(1, time.Date(2026, 9, 1, 12, 0, 0, 0, almaty), 40, "low", 2)
	// Earlier in the month of the build: the build's own score replaces it.
	s.recorded(1, time.Date(2026, 10, 2, 12, 0, 0, 0, almaty), 20, "low", 2)
	s.score(1, 50, "low")
	got := s.compute(t)

	for _, point := range []struct {
		month time.Time
		score int64
	}{{month(2026, 8), 30}, {month(2026, 9), 40}, {month(2026, 10), 50}} {
		check(t, got.row(t, "company_risk_trend", map[string]any{"bin": "A", "year": 0, "period": point.month}),
			map[string]int64{"risk_score": point.score, "contracts_count": 1})
		check(t, got.row(t, "company_risk_trend", map[string]any{"bin": "B", "year": 2025, "period": point.month}),
			map[string]int64{"risk_score": point.score})
		check(t, got.row(t, "company_regional_risk_trend",
			map[string]any{"bin": "A", "year": 2025, "region_id": 7, "period": point.month}),
			map[string]int64{"score_sum": point.score, "score_max": point.score, "contracts_count": 1})
	}
	if n := len(got.rows("company_risk_trend", map[string]any{"bin": "A", "year": 0})); n != 3 {
		t.Errorf("trend of A has %d months, want 3", n)
	}
}

func TestTrendCoversTheMonthOfTheBuildAndFiveBeforeInKazakhstan(t *testing.T) {
	var s scene
	s.contract(1, 2025, 7, "A", "B")
	// 30 April in UTC and 1 May in Kazakhstan: the first month of the window.
	s.recorded(1, time.Date(2026, 4, 30, 19, 30, 0, 0, time.UTC), 10, "low", 2)
	// The last instant of April in Kazakhstan, before the window.
	s.recorded(1, time.Date(2026, 4, 30, 18, 59, 0, 0, time.UTC), 99, "high", 2)
	// Recorded after the build's instant, by a later build.
	s.recorded(1, asOf.Add(time.Hour), 77, "medium", 2)
	got := s.compute(t)

	trend := got.rows("company_risk_trend", map[string]any{"bin": "A", "year": 0})
	if len(trend) != 1 {
		t.Fatalf("trend of A: %v, want May only", trend)
	}
	check(t, got.row(t, "company_risk_trend", map[string]any{"bin": "A", "year": 0, "period": month(2026, 5)}),
		map[string]int64{"risk_score": 10})
}

func TestTrendSkipsOtherAlgorithmsAndUnknownLevels(t *testing.T) {
	var s scene
	s.contract(1, 2025, 7, "A", "B")
	s.score(1, 30, "low")
	s.recorded(1, time.Date(2026, 8, 3, 12, 0, 0, 0, almaty), 80, "high", 1)
	s.recorded(1, time.Date(2026, 9, 3, 12, 0, 0, 0, almaty), 60, "unknown", 2)
	// The build's own score is unknown: September keeps its known score.
	s.contract(2, 2025, 7, "C", "D")
	s.recorded(2, time.Date(2026, 9, 3, 12, 0, 0, 0, almaty), 45, "low", 2)
	s.score(2, 0, "unknown")
	got := s.compute(t)

	if trend := got.rows("company_risk_trend", map[string]any{"bin": "A", "year": 0}); len(trend) != 1 {
		t.Errorf("trend of A: %v, want only the build's month", trend)
	}
	check(t, got.row(t, "company_risk_trend", map[string]any{"bin": "C", "year": 0, "period": month(2026, 9)}),
		map[string]int64{"risk_score": 45})
	if trend := got.rows("company_risk_trend", map[string]any{"bin": "C", "year": 0}); len(trend) != 1 {
		t.Errorf("trend of C: %v, want September only", trend)
	}
	if rows := got.rows("company_risk", map[string]any{"bin": "C"}); len(rows) != 0 {
		t.Errorf("C has no known score in the build: %v", rows)
	}
}

func TestTrendDescribesContractsAsTheyAreNow(t *testing.T) {
	var s scene
	// No longer scored, but scored in September: the trend shows it under
	// its current year, region, and parties.
	s.contract(1, 2024, 9, "A", "B")
	s.recorded(1, time.Date(2026, 9, 3, 12, 0, 0, 0, almaty), 70, "medium", 2)
	got := s.compute(t)

	check(t, got.row(t, "company_regional_risk_trend",
		map[string]any{"bin": "B", "year": 2024, "region_id": 9, "period": month(2026, 9)}),
		map[string]int64{"risk_score": 70, "contracts_count": 1})
	if n := len(got["company_regional_risk_trend"]); n != 4 {
		t.Errorf("regional trend has %d rows, want A and B under 2024 and 0", n)
	}
	if n := len(got["company_risk"]); n != 0 {
		t.Errorf("the summary has rows without scores in the build: %d", n)
	}
}

func TestAsOfMustBeAnInstant(t *testing.T) {
	built := modtest.Run(t, modtest.Fixtures{})
	ctx := context.Background()
	for _, value := range []float64{0, -1, 1.5} {
		_, err := companyrisk.Module.Compute(ctx, built.DB, built.BuildID, map[string]float64{companyrisk.ParamAsOf: value})
		if !errors.Is(err, module.ErrInvalid) {
			t.Errorf("as_of %v: got %v, want an invalid request", value, err)
		}
	}
}
