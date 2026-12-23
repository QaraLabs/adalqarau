package query

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

// AggregateFunction computes one value from the rows of a group.
type AggregateFunction int

// Aggregate functions.
const (
	// CountDistinct counts the distinct combinations of its columns.
	CountDistinct AggregateFunction = iota + 1
	// Sum adds up its columns: their sum per row, across the rows.
	Sum
	// Max is the greatest value of its one column.
	Max
)

// Measure is one aggregate of a group, returned under Name.
type Measure struct {
	Name     string
	Function AggregateFunction
	Columns  []string
}

// ArithmeticOperator combines two integers.
type ArithmeticOperator int

// Arithmetic operators.
const (
	Add ArithmeticOperator = iota + 1
	Subtract
	Multiply
	// Divide is integer division rounding toward zero; a zero divisor
	// gives zero.
	Divide
)

// Expression is an integer computed from the measures of a group: a
// measure, a constant, or an operator applied to two expressions. Exactly
// one of Measure, Operator, or the constant is meant: Operator when set,
// otherwise Measure when set, otherwise Integer.
type Expression struct {
	Measure     string
	Integer     int64
	Operator    ArithmeticOperator
	Left, Right *Expression
}

// Formula is an expression returned under Name.
type Formula struct {
	Name       string
	Expression Expression
}

// AggregateRequest groups the rows of one table. Measures and formulas can
// be filtered (Having) and sorted on by name.
type AggregateRequest struct {
	Scope   Scope
	Where   []Clause
	GroupBy []string
	// Measures and Formulas are returned after the grouped columns, in order.
	Measures []Measure
	Formulas []Formula
	// Having compares measures and formulas; every clause must hold.
	Having []Clause
	// OrderBy names grouped columns, measures, or formulas. The grouped
	// columns are always appended, so pages are stable.
	OrderBy   []Order
	Limit     uint32
	Offset    uint64
	WithTotal bool
}

// Bounds of an aggregate request, so one request cannot make the server
// compile an unbounded expression.
const (
	maxMeasures        = 64
	maxExpressionNodes = 64
)

var aggregateName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Aggregate returns one page of the groups of a table of a build.
//
// When the grouped columns include the table's whole key, every group is one
// row: the measures are computed per row and nothing is grouped, so the page
// is a top-N read rather than an aggregation of every row in memory.
func (r *Reader) Aggregate(ctx context.Context, buildID string, table module.Table, request AggregateRequest) (Result, error) {
	if request.Limit > MaxPageSize {
		return Result{}, fmt.Errorf("%w: page limit %d exceeds %d", ErrInvalid, request.Limit, MaxPageSize)
	}
	if request.Limit == 0 && !request.WithTotal {
		return Result{}, fmt.Errorf("%w: a query needs a page limit or a requested total", ErrInvalid)
	}
	compiled, err := compileAggregate(table, request)
	if err != nil {
		return Result{}, err
	}
	result := Result{Columns: compiled.names}

	runCount := func(qctx context.Context) (uint64, error) {
		countSQL := r.db.Render("SELECT count() FROM ("+compiled.sql(table)+")", buildID)
		var total uint64
		if countErr := r.db.QueryRow(qctx, countSQL, compiled.args...).Scan(&total); countErr != nil {
			return 0, fmt.Errorf("aggregate %s: count: %w", table.Name, readError(countErr))
		}
		return total, nil
	}
	runPage := func(qctx context.Context) ([][]any, error) {
		settings := ""
		if compiled.perRow {
			settings = " SETTINGS query_plan_max_limit_for_lazy_materialization = 0"
		}
		pageSQL := r.db.Render(fmt.Sprintf("%s%s LIMIT %d OFFSET %d%s",
			compiled.sql(table), compiled.orderBy, request.Limit, request.Offset, settings), buildID)
		rows, queryErr := r.db.Query(qctx, pageSQL, compiled.args...)
		if queryErr != nil {
			return nil, fmt.Errorf("aggregate %s: %w", table.Name, readError(queryErr))
		}
		defer rows.Close()
		scanner := compiled.newScanner()
		out := make([][]any, 0, min(request.Limit, 64))
		for rows.Next() {
			row, scanErr := scanner.scan(rows.Scan)
			if scanErr != nil {
				return nil, fmt.Errorf("aggregate %s: scan: %w", table.Name, scanErr)
			}
			out = append(out, row)
		}
		if rowsErr := rows.Err(); rowsErr != nil {
			return nil, fmt.Errorf("aggregate %s: %w", table.Name, readError(rowsErr))
		}
		return out, nil
	}

	switch {
	case request.WithTotal && request.Limit > 0:
		g, gctx := errgroup.WithContext(ctx)
		g.Go(func() error {
			total, countErr := runCount(gctx)
			if countErr != nil {
				return countErr
			}
			result.Total = total
			return nil
		})
		g.Go(func() error {
			pageRows, pageErr := runPage(gctx)
			if pageErr != nil {
				return pageErr
			}
			result.Rows = pageRows
			return nil
		})
		if err = g.Wait(); err != nil {
			return Result{}, err
		}
	case request.WithTotal:
		if result.Total, err = runCount(ctx); err != nil {
			return Result{}, err
		}
	default:
		if result.Rows, err = runPage(ctx); err != nil {
			return Result{}, err
		}
	}
	return result, nil
}

// aggregateStatement is a compiled aggregate request. The embedded statement
// holds the WHERE clause, the bound values, and the output columns under
// their SQL aliases, which scan reads.
type aggregateStatement struct {
	statement
	// names are the output columns as the caller named them.
	names []string
	// perRow is set when every group is one row of the table.
	perRow  bool
	groupBy []string
	selects []string
	having  string
}

// output is a measure or formula the request can refer to by name.
type output struct {
	alias string
	kind  module.Kind
}

func compileAggregate(table module.Table, request AggregateRequest) (*aggregateStatement, error) {
	if len(request.GroupBy) == 0 {
		return nil, fmt.Errorf("%w: an aggregate needs grouped columns", ErrInvalid)
	}
	compiled := &aggregateStatement{}
	where, err := compile(table, Request{Scope: request.Scope, Where: request.Where, Columns: request.GroupBy})
	if err != nil {
		return nil, err
	}
	compiled.where, compiled.args = where.where, where.args
	if len(request.Measures)+len(request.Formulas) > maxMeasures {
		return nil, fmt.Errorf("%w: more than %d measures and formulas", ErrInvalid, maxMeasures)
	}

	compiled.perRow = true
	for _, key := range table.Key {
		if !slices.Contains(request.GroupBy, key) {
			compiled.perRow = false
		}
	}

	outputs := make(map[string]output)
	claim := func(name string) error {
		if !aggregateName.MatchString(name) {
			return fmt.Errorf("%w: %q is not a valid name for a measure", ErrInvalid, name)
		}
		if _, taken := table.Column(name); taken {
			return fmt.Errorf("%w: measure %s has the name of a column of %s", ErrInvalid, name, table.Name)
		}
		if _, taken := outputs[name]; taken {
			return fmt.Errorf("%w: two measures are named %s", ErrInvalid, name)
		}
		return nil
	}

	for i, column := range where.columns {
		if column.Kind == module.Integers || column.Kind == module.Texts {
			return nil, fmt.Errorf("%w: cannot group by list column %s", ErrInvalid, column.Name)
		}
		if slices.Contains(compiled.groupBy, chdb.QuoteIdent(column.Name)) {
			return nil, fmt.Errorf("%w: column %s is grouped twice", ErrInvalid, column.Name)
		}
		alias := fmt.Sprintf("__g%d", i)
		compiled.groupBy = append(compiled.groupBy, chdb.QuoteIdent(column.Name))
		compiled.add(alias, column.Name, column.Kind,
			"CAST("+chdb.QuoteIdent(column.Name)+" AS "+storageTypes[column.Kind]+")")
	}

	for i, measure := range request.Measures {
		if err = claim(measure.Name); err != nil {
			return nil, err
		}
		expression, kind, measureErr := compiled.measure(table, measure)
		if measureErr != nil {
			return nil, measureErr
		}
		alias := fmt.Sprintf("__m%d", i)
		outputs[measure.Name] = output{alias: alias, kind: kind}
		compiled.add(alias, measure.Name, kind, "CAST("+expression+" AS "+storageTypes[kind]+")")
	}

	for i, formula := range request.Formulas {
		if err = claim(formula.Name); err != nil {
			return nil, err
		}
		nodes := 0
		expression, formulaErr := arithmetic(formula.Expression, outputs, &nodes)
		if formulaErr != nil {
			return nil, fmt.Errorf("formula %s: %w", formula.Name, formulaErr)
		}
		alias := fmt.Sprintf("__f%d", i)
		outputs[formula.Name] = output{alias: alias, kind: module.Integer}
		compiled.add(alias, formula.Name, module.Integer, "CAST("+expression+" AS "+storageTypes[module.Integer]+")")
	}

	var clauses []string
	for _, clause := range request.Having {
		if len(clause) == 0 {
			return nil, fmt.Errorf("%w: empty clause", ErrInvalid)
		}
		alternatives := make([]string, 0, len(clause))
		for _, condition := range clause {
			target, ok := outputs[condition.Column]
			if !ok {
				return nil, fmt.Errorf("%w: no measure %q to compare", ErrInvalid, condition.Column)
			}
			expression, conditionErr := compiled.compare(module.Column{Name: condition.Column, Kind: target.kind}, target.alias, condition)
			if conditionErr != nil {
				return nil, conditionErr
			}
			alternatives = append(alternatives, expression)
		}
		clauses = append(clauses, "("+strings.Join(alternatives, " OR ")+")")
	}
	if len(clauses) > 0 {
		compiled.having = strings.Join(clauses, " AND ")
	}

	if err = compiled.aggregateOrder(request, outputs); err != nil {
		return nil, err
	}
	return compiled, nil
}

// add appends an output column.
func (s *aggregateStatement) add(alias, name string, kind module.Kind, expression string) {
	s.columns = append(s.columns, module.Column{Name: alias, Kind: kind})
	s.names = append(s.names, name)
	s.selects = append(s.selects, expression+" AS "+chdb.QuoteIdent(alias))
}

// measure returns the SQL of a measure and the kind of its value.
func (s *aggregateStatement) measure(table module.Table, measure Measure) (string, module.Kind, error) {
	if len(measure.Columns) == 0 {
		return "", 0, fmt.Errorf("%w: measure %s reads no column", ErrInvalid, measure.Name)
	}
	columns := make([]module.Column, 0, len(measure.Columns))
	names := make([]string, 0, len(measure.Columns))
	for _, name := range measure.Columns {
		column, ok := table.Column(name)
		if !ok {
			return "", 0, fmt.Errorf("%w: table %s has no column %q", ErrInvalid, table.Name, name)
		}
		if column.Kind == module.Integers || column.Kind == module.Texts {
			return "", 0, fmt.Errorf("%w: measure %s cannot read list column %s", ErrInvalid, measure.Name, name)
		}
		columns = append(columns, column)
		names = append(names, chdb.QuoteIdent(column.Name))
	}
	numeric := func() (module.Kind, error) {
		kind := module.Integer
		for _, column := range columns {
			switch column.Kind {
			case module.Integer:
			case module.Number:
				kind = module.Number
			default:
				return 0, fmt.Errorf("%w: measure %s needs numeric columns, %s is not", ErrInvalid, measure.Name, column.Name)
			}
		}
		return kind, nil
	}

	switch measure.Function {
	case CountDistinct:
		if s.perRow {
			// A group of one row holds one combination, unless a value is
			// missing, which uniqExact does not count either.
			missing := make([]string, 0, len(names))
			for _, name := range names {
				missing = append(missing, "isNull("+name+")")
			}
			return "if(" + strings.Join(missing, " OR ") + ", 0, 1)", module.Integer, nil
		}
		return "uniqExact(" + strings.Join(names, ", ") + ")", module.Integer, nil
	case Sum:
		kind, err := numeric()
		if err != nil {
			return "", 0, err
		}
		perRow := "(" + strings.Join(names, " + ") + ")"
		if s.perRow {
			return perRow, kind, nil
		}
		return "sum" + perRow, kind, nil
	case Max:
		kind, err := numeric()
		if err != nil {
			return "", 0, err
		}
		if len(names) != 1 {
			return "", 0, fmt.Errorf("%w: measure %s takes the maximum of one column", ErrInvalid, measure.Name)
		}
		if s.perRow {
			return names[0], kind, nil
		}
		return "max(" + names[0] + ")", kind, nil
	default:
		return "", 0, fmt.Errorf("%w: measure %s has an unknown function %d", ErrInvalid, measure.Name, measure.Function)
	}
}

// arithmetic returns the SQL of an integer expression over measures. Every
// constant is written as a literal of a parsed int64, never as caller text.
func arithmetic(expression Expression, outputs map[string]output, nodes *int) (string, error) {
	*nodes++
	if *nodes > maxExpressionNodes {
		return "", fmt.Errorf("%w: expression has more than %d terms", ErrInvalid, maxExpressionNodes)
	}
	if expression.Operator == 0 {
		if expression.Measure == "" {
			return fmt.Sprintf("toInt64(%d)", expression.Integer), nil
		}
		target, ok := outputs[expression.Measure]
		if !ok {
			return "", fmt.Errorf("%w: no measure %q before the formula", ErrInvalid, expression.Measure)
		}
		if target.kind != module.Integer {
			return "", fmt.Errorf("%w: measure %s is not an integer", ErrInvalid, expression.Measure)
		}
		return chdb.QuoteIdent(target.alias), nil
	}
	if expression.Left == nil || expression.Right == nil {
		return "", fmt.Errorf("%w: an operator needs two operands", ErrInvalid)
	}
	left, err := arithmetic(*expression.Left, outputs, nodes)
	if err != nil {
		return "", err
	}
	right, err := arithmetic(*expression.Right, outputs, nodes)
	if err != nil {
		return "", err
	}
	functions := map[ArithmeticOperator]string{Add: "plus", Subtract: "minus", Multiply: "multiply", Divide: "intDivOrZero"}
	function, ok := functions[expression.Operator]
	if !ok {
		return "", fmt.Errorf("%w: unknown operator %d", ErrInvalid, expression.Operator)
	}
	return "toInt64(" + function + "(" + left + ", " + right + "))", nil
}

func (s *aggregateStatement) aggregateOrder(request AggregateRequest, outputs map[string]output) error {
	var terms []string
	ordered := make(map[string]bool)
	add := func(expression string, descending bool) {
		if ordered[expression] {
			return
		}
		ordered[expression] = true
		direction := " ASC"
		if descending {
			direction = " DESC"
		}
		terms = append(terms, expression+direction)
	}
	for _, order := range request.OrderBy {
		if target, ok := outputs[order.Column]; ok {
			add(chdb.QuoteIdent(target.alias), order.Descending)
			continue
		}
		if !slices.Contains(request.GroupBy, order.Column) {
			return fmt.Errorf("%w: an aggregate can sort only by grouped columns and measures, not %q", ErrInvalid, order.Column)
		}
		add(chdb.QuoteIdent(order.Column), order.Descending)
	}
	for _, column := range s.groupBy {
		add(column, false)
	}
	s.orderBy = " ORDER BY " + strings.Join(terms, ", ")
	return nil
}

// sql is the grouping query without its order and page.
func (s *aggregateStatement) sql(table module.Table) string {
	from := s.from(table)
	if s.perRow {
		// One row per group: the conditions on measures are conditions on
		// the row.
		if s.having != "" {
			if s.where == "" {
				from += " WHERE " + s.having
			} else {
				from += " AND " + s.having
			}
		}
		return "SELECT " + strings.Join(s.selects, ", ") + from
	}
	sql := "SELECT " + strings.Join(s.selects, ", ") + from + " GROUP BY " + strings.Join(s.groupBy, ", ")
	if s.having != "" {
		sql += " HAVING " + s.having
	}
	return sql
}
