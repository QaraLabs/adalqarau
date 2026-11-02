package companysearch_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/companysearch"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
)

// inputs are the tables the step reads, with the columns it reads. The
// required modules are tested on their own; here their output is given.
var inputs = []string{
	"CREATE DATABASE ${build}",
	`CREATE TABLE ${build}.company_cards (bin String, pid Int64, name_ru String, full_name_ru String,
		name_kk String, full_name_kk String) ENGINE = MergeTree ORDER BY (bin, pid)`,
	// Company A has two cards. Names sort by letters before punctuation.
	`INSERT INTO ${build}.company_cards VALUES
		('A', 1, '"Бета"', '', '', ''), ('A', 2, 'Альфа', '', '', ''),
		('B', 3, 'Гамма', '', '', ''), ('C', 4, 'Без сигналов', '', '', '')`,
	`CREATE TABLE ${build}.company_indicator_counts (bin String, ` + countColumns + `) ENGINE = MergeTree ORDER BY bin`,
	`INSERT INTO ${build}.company_indicator_counts (bin, super_dumping, direct_award_concentration, total_count) VALUES
		('A', 2, 1, 3), ('B', 1, 0, 1)`,
	`CREATE TABLE ${build}.company_indicator_region_counts (bin String, region_id UInt16, ` + countColumns + `)
		ENGINE = MergeTree ORDER BY (bin, region_id)`,
	// A's direct-award signal is reported in regions 1 and 2, so the region
	// counts hold it twice.
	`INSERT INTO ${build}.company_indicator_region_counts (bin, region_id, super_dumping, direct_award_concentration, total_count) VALUES
		('A', 1, 2, 1, 3), ('A', 2, 0, 1, 1), ('B', 3, 1, 0, 1)`,
	`CREATE TABLE ${build}.company_indicator_signals (bin String, indicator LowCardinality(String), signal_id Int64,
		year UInt16, region_id UInt16) ENGINE = MergeTree ORDER BY (bin, region_id, indicator, signal_id, year)`,
	`INSERT INTO ${build}.company_indicator_signals VALUES
		('A', 'super_dumping', 10, 2025, 1), ('A', 'super_dumping', 11, 2025, 1),
		('A', 'direct_award_concentration', 20, 2025, 1), ('A', 'direct_award_concentration', 20, 2025, 2),
		('B', 'super_dumping', 12, 2025, 3)`,
	`CREATE TABLE ${build}.company_risk (bin String, year UInt16, risk_score Int64, suspicious_contracts_count Int64)
		ENGINE = MergeTree ORDER BY (bin, year)`,
	`INSERT INTO ${build}.company_risk VALUES ('A', 0, 55, 4), ('A', 2025, 99, 1)`,
	`CREATE TABLE ${build}.company_regional_risk (bin String, year UInt16, region_id UInt16, score_sum Int64,
		score_max Int64, contracts_count Int64) ENGINE = MergeTree ORDER BY (bin, year, region_id)`,
	// A has risk in region 3, where it has no signal.
	`INSERT INTO ${build}.company_regional_risk VALUES ('A', 0, 1, 100, 60, 2), ('A', 0, 3, 40, 40, 1), ('A', 2025, 1, 1, 1, 1)`,
}

var countColumns = func() string {
	text := ""
	for _, name := range companysearch.Indicators {
		text += name + " Int64, "
	}
	return text + "total_count Int64"
}()

func build(t *testing.T) *modtest.Built {
	t.Helper()
	db := chtest.Open(t)
	built := &modtest.Built{DB: db, BuildID: "t"}
	for _, statement := range inputs {
		require.NoError(t, db.Exec(context.Background(), db.Render(statement, built.BuildID)), statement)
	}
	require.NoError(t, companysearch.Module.Validate())
	_, err := companysearch.Module.Compute(context.Background(), db, built.BuildID, nil)
	require.NoError(t, err)
	return built
}

func TestNationalRowsAreCardsOfCompaniesWithSignals(t *testing.T) {
	t.Parallel()
	built := build(t)
	rows := built.Rows(t, companysearch.Module.Tables[0])

	type card struct {
		pid, order, superDumping, total, risk, scored int64
	}
	got := make([]card, 0, len(rows))
	for _, row := range rows {
		got = append(got, card{
			integer(t, row["pid"]), integer(t, row["name_order"]), integer(t, row["super_dumping"]),
			integer(t, row["total_count"]), integer(t, row["risk_score"]), integer(t, row["risk_contracts"]),
		})
	}
	// A card without signals is not listed; the risk is the one of every
	// year. "Бета" sorts after "Альфа" although the quote comes first in
	// bytes, as in PostgreSQL.
	assert.Equal(t, []card{
		{pid: 1, order: 2, superDumping: 2, total: 3, risk: 55, scored: 4},
		{pid: 2, order: 0, superDumping: 2, total: 3, risk: 55, scored: 4},
		{pid: 3, order: 3, superDumping: 1, total: 1},
	}, got)
}

func TestRegionalRowsCountASignalOfSeveralRegionsOnce(t *testing.T) {
	t.Parallel()
	built := build(t)
	table := companysearch.Module.Tables[1]
	reader := query.NewReader(built.DB)

	visible := func(regions ...int32) map[int64][4]int64 {
		result, err := reader.Aggregate(context.Background(), built.BuildID, table, query.AggregateRequest{
			Scope:   query.Scope{Regions: regions},
			GroupBy: []string{"pid"},
			Measures: []query.Measure{
				{Name: "total", Function: query.Sum, Columns: []string{"total_count"}},
				{Name: "awards", Function: query.Sum, Columns: []string{"direct_award_concentration"}},
				{Name: "score_sum", Function: query.Sum, Columns: []string{"risk_score_sum"}},
				{Name: "scored", Function: query.Sum, Columns: []string{"risk_contracts"}},
			},
			Limit: 10,
		})
		require.NoError(t, err)
		byPID := make(map[int64][4]int64)
		for _, row := range result.Rows {
			byPID[integer(t, row[0])] = [4]int64{integer(t, row[1]), integer(t, row[2]), integer(t, row[3]), integer(t, row[4])}
		}
		return byPID
	}

	both := visible(1, 2)
	assert.Equal(t, [4]int64{3, 1, 100, 2}, both[1], "two dumping signals and the award once")
	assert.Equal(t, both[1], both[2], "every card of the company")
	assert.Equal(t, [4]int64{1, 1, 0, 0}, visible(2)[1], "the award is visible from either region")
	// Region 3 shows A's risk there but no signal of A.
	three := visible(3)
	assert.Equal(t, [4]int64{0, 0, 40, 1}, three[1])
	assert.Equal(t, [4]int64{1, 0, 0, 0}, three[3])
}

func integer(t *testing.T, value any) int64 {
	t.Helper()
	integer, ok := value.(int64)
	require.True(t, ok, "%v is not an integer", value)
	return integer
}
