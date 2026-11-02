// Package yearly runs projection steps one financial year at a time.
//
// A projection whose statement holds per-key state for every year at once,
// such as distinct customer-supplier pairs, needs memory that grows with the
// history. Computing it one year at a time bounds that memory by the largest
// year instead.
package yearly

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

// Parameters every yearly projection takes: the first and the last financial
// year it covers, both inclusive.
const (
	ParamMinYear = "min_year"
	ParamMaxYear = "max_year"
)

// Step runs the statements of one projection in a build.
type Step struct {
	DB      *chdb.DB
	BuildID string
	// Args are bound to every statement. Statements may leave some unused.
	Args []any
}

// New validates the year range in params and returns a step whose statements
// get every parameter, the year range as integers.
func New(db *chdb.DB, buildID string, params map[string]float64) (Step, error) {
	minYear, maxYear := params[ParamMinYear], params[ParamMaxYear]
	if minYear != float64(int(minYear)) || maxYear != float64(int(maxYear)) ||
		minYear < 1 || maxYear > 9999 || minYear > maxYear {
		return Step{}, fmt.Errorf("%w: %s and %s must be years, the first not after the second",
			module.ErrInvalid, ParamMinYear, ParamMaxYear)
	}
	args := make([]any, 0, len(params))
	for name, value := range params {
		if name == ParamMinYear || name == ParamMaxYear {
			args = append(args, clickhouse.Named(name, uint16(value)))
			continue
		}
		args = append(args, clickhouse.Named(name, value))
	}
	return Step{DB: db, BuildID: buildID, Args: args}, nil
}

// Exec runs the statements of sql in order with the step's arguments and the
// given extra ones.
func (s Step) Exec(ctx context.Context, sql string, extra ...any) error {
	args := append(append([]any{}, s.Args...), extra...)
	for i, statement := range chdb.SplitStatements(sql) {
		if err := s.DB.Exec(ctx, s.DB.Render(statement, s.BuildID), args...); err != nil {
			return fmt.Errorf("statement %d: %w", i+1, err)
		}
	}
	return nil
}

// EachYear runs sql once for every financial year from min_year to max_year
// that has contracts, in order, with the year bound as @year.
func (s Step) EachYear(ctx context.Context, sql string) error {
	const list = "SELECT DISTINCT fin_year FROM ${build}.contracts" +
		" WHERE fin_year BETWEEN @min_year AND @max_year ORDER BY fin_year"
	rows, err := s.DB.Query(ctx, s.DB.Render(list, s.BuildID), s.Args...)
	if err != nil {
		return fmt.Errorf("list financial years: %w", err)
	}
	var years []uint16
	for rows.Next() {
		var year uint16
		if err = rows.Scan(&year); err != nil {
			_ = rows.Close()
			return fmt.Errorf("list financial years: %w", err)
		}
		years = append(years, year)
	}
	if err = rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("list financial years: %w", err)
	}
	if err = rows.Close(); err != nil {
		return fmt.Errorf("list financial years: %w", err)
	}

	for _, year := range years {
		if err = s.Exec(ctx, sql, clickhouse.Named("year", year)); err != nil {
			return fmt.Errorf("financial year %d: %w", year, err)
		}
	}
	return nil
}
