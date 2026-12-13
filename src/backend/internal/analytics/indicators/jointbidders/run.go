package jointbidders

import (
	"context"
	"fmt"
	"slices"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

// firstYear is the first financial year the indicator covers.
const firstYear = 2016

// collusionParts is the number of parts in which the collusion window is
// computed: its membership, what its tenders buy, and its candidate pairs.
// The window is always twelve months, so a part grows only with yearly
// volume. On a window of 2.7 million tenders, three times today's, the
// membership of one part took 140 MiB.
const collusionParts = 16

// tendersPerPart is about how many tenders one part of a period covers in
// batch.sql, which holds members and pairs in memory per part.
const tendersPerPart = 100_000

// triplesPerPart is about how many triples, as found from each anchor, one
// part of triples.sql holds. Their evidence takes a few KiB each: at 2.8
// times today's volume a part peaked at 550 MiB. Triples grow much faster
// than tenders as months get denser: the densest month of the 2025 slice has
// 132 thousand tenders and 39 thousand triples, a generated month made of
// three copies of a slice month 2 million.
const triplesPerPart = 100_000

// run computes the step. The collusion evidence comes first, because pairs
// and triples carry it; then every period that has tenders is computed on its
// own, a dense one in parts, which bounds memory by a part of a month instead
// of the whole history.
func run(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64) error {
	throughYear, throughMonth := int(params[ParamThroughYear]), int(params[ParamThroughMonth])
	if float64(throughYear) != params[ParamThroughYear] || throughYear < firstYear || throughYear > 9999 {
		return fmt.Errorf("%w: %s must be a year from %d", module.ErrInvalid, ParamThroughYear, firstYear)
	}
	if float64(throughMonth) != params[ParamThroughMonth] || throughMonth < 1 || throughMonth > 12 {
		return fmt.Errorf("%w: %s must be a month from 1 to 12", module.ErrInvalid, ParamThroughMonth)
	}

	step := runner{db: db, buildID: buildID, args: []any{
		clickhouse.Named(ParamThreshold, params[ParamThreshold]),
		clickhouse.Named(ParamThroughYear, throughYear),
		clickhouse.Named(ParamThroughMonth, throughMonth),
	}}

	if err := step.exec(ctx, prepareSQL); err != nil {
		return fmt.Errorf("prepare: %w", err)
	}

	ranges, err := db.KeyRanges(ctx, db.Render("${build}.contracts", buildID), "id", chdb.BatchSize)
	if err != nil {
		return fmt.Errorf("contract months: %w", err)
	}
	for _, r := range ranges {
		err = step.exec(ctx, contractMonthsSQL,
			clickhouse.Named("contract_from", r.From), clickhouse.Named("contract_to", r.To))
		if err != nil {
			return fmt.Errorf("contract months, contracts %d to %d: %w", r.From, r.To, err)
		}
	}

	if err = step.parts(ctx, collusionMembershipSQL, collusionParts); err != nil {
		return fmt.Errorf("collusion membership: %w", err)
	}
	if err = step.parts(ctx, collusionPairsSQL, collusionParts); err != nil {
		return fmt.Errorf("collusion pairs: %w", err)
	}
	if err = step.exec(ctx, collusionSQL); err != nil {
		return fmt.Errorf("collusion: %w", err)
	}

	periods, err := step.periods(ctx)
	if err != nil {
		return err
	}
	for _, period := range periods {
		if err = step.period(ctx, period); err != nil {
			return fmt.Errorf("period %d-%02d: %w", period.year, period.month, err)
		}
	}

	if err = step.exec(ctx, cleanupSQL); err != nil {
		return fmt.Errorf("cleanup: %w", err)
	}
	return nil
}

type period struct {
	year    uint16
	month   uint8
	tenders uint64
}

type runner struct {
	db      *chdb.DB
	buildID string
	args    []any
}

// exec runs the statements of one file in order with the step's parameters
// and the given extra ones.
func (r runner) exec(ctx context.Context, sql string, extra ...any) error {
	args := append(slices.Clip(r.args), extra...)
	for i, statement := range chdb.SplitStatements(sql) {
		if err := r.db.Exec(ctx, r.db.Render(statement, r.buildID), args...); err != nil {
			return fmt.Errorf("statement %d: %w", i+1, err)
		}
	}
	return nil
}

// parts runs each statement of one file once for every part, @part from 0 to
// @part_count - 1, before the next statement, because a statement may read
// what the previous one wrote in every part.
func (r runner) parts(ctx context.Context, sql string, parts uint64, extra ...any) error {
	args := append(append(slices.Clip(r.args), extra...), clickhouse.Named("part_count", parts))
	for i, statement := range chdb.SplitStatements(sql) {
		statement = r.db.Render(statement, r.buildID)
		for part := range parts {
			if err := r.db.Exec(ctx, statement, append(slices.Clip(args), clickhouse.Named("part", part))...); err != nil {
				return fmt.Errorf("statement %d, part %d of %d: %w", i+1, part+1, parts, err)
			}
		}
	}
	return nil
}

// period computes one year-month: its members and pairs in parts of about
// tendersPerPart tenders, then its triples in parts of about triplesPerPart
// triples.
func (r runner) period(ctx context.Context, p period) error {
	key := []any{clickhouse.Named("batch_year", p.year), clickhouse.Named("batch_month", p.month)}
	if err := r.parts(ctx, batchSQL, partCount(p.tenders, tendersPerPart), key...); err != nil {
		return err
	}

	var triples uint64
	count := r.db.Render(tripleCandidatesSQL, r.buildID)
	if err := r.db.QueryRow(ctx, count, append(slices.Clip(r.args), key...)...).Scan(&triples); err != nil {
		return fmt.Errorf("count triples: %w", err)
	}
	if triples == 0 {
		return nil
	}
	if err := r.parts(ctx, triplesSQL, partCount(triples, triplesPerPart), key...); err != nil {
		return fmt.Errorf("triples: %w", err)
	}
	return nil
}

// partCount is the number of parts of about size items each that n items
// are cut into, at least one.
func partCount(n, size uint64) uint64 {
	return max(1, (n+size-1)/size)
}

// periods lists the year-months that have contracts of tenders with
// participants, in order, with about how many tenders each has.
func (r runner) periods(ctx context.Context) ([]period, error) {
	rows, err := r.db.Query(ctx, r.db.Render(
		"SELECT year, month, uniq(trd_buy_id) FROM ${build}.joint_bidders_contract_months GROUP BY year, month ORDER BY year, month",
		r.buildID))
	if err != nil {
		return nil, fmt.Errorf("list periods: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var periods []period
	for rows.Next() {
		var next period
		if err = rows.Scan(&next.year, &next.month, &next.tenders); err != nil {
			return nil, fmt.Errorf("list periods: %w", err)
		}
		periods = append(periods, next)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list periods: %w", err)
	}
	return periods, nil
}
