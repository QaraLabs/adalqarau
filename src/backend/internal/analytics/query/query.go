// Package query reads declared tables of a build. A request names a table,
// columns, and conditions built from a fixed set of operators; the package
// turns it into SQL in which every identifier comes from the table's
// declaration and every value is a bound parameter.
package query

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"golang.org/x/sync/errgroup"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
)

var (
	// ErrInvalid marks a request the caller must fix before retrying.
	ErrInvalid = errors.New("invalid query")
	// ErrScope means the caller's scope does not allow reading the table.
	ErrScope = errors.New("scope does not allow this table")
	// ErrOutdated means the build was computed by a release that did not
	// write a table or column the read names.
	ErrOutdated = errors.New("the build lacks what this read needs")
)

// ClickHouse error codes of a name that does not exist.
const (
	codeUnknownIdentifier = 47
	codeUnknownTable      = 60
)

// readError names a read of an older build. Every identifier of a read comes
// from a declaration, and module tests read every declared column of a build
// of the same code, so an unknown one means the build was computed by other
// code.
func readError(err error) error {
	if exception, ok := errors.AsType[*clickhouse.Exception](err); ok &&
		(exception.Code == codeUnknownIdentifier || exception.Code == codeUnknownTable) {
		return fmt.Errorf("%w: %w", ErrOutdated, err)
	}
	return err
}

// MaxPageSize bounds one page of a query.
const MaxPageSize = 1000

// exportBatchSize is the number of rows handed to an export consumer at once.
const exportBatchSize = 2000

// calendarZone is the zone calendar units are evaluated in.
const calendarZone = "Asia/Almaty"

// readSettings makes WHERE and ORDER BY see the stored columns. selectList
// casts every column under its own name, and ClickHouse otherwise resolves a
// name to that alias first: the cast hides the primary key, so a keyset page
// of a table scans the whole table instead of reading from the cursor.
//
// A page sorts on a few columns and returns every declared column. ClickHouse
// reads the other columns only for the rows that survive LIMIT, but by default
// only for LIMIT 10 or less; without that, a page of a wide table reads every
// column of every matching row, gigabytes for a 50-row page. The cap is lifted
// because MaxPageSize already bounds a page.
const readSettings = " SETTINGS prefer_column_name_to_alias = 1, query_plan_max_limit_for_lazy_materialization = 0"

// Scope is the set of regions the caller may read. The zero value grants
// nothing and is rejected, so a query cannot run unscoped by omission.
type Scope struct {
	AllRegions bool
	Regions    []int32
}

// Operator compares a column with the values of a condition.
type Operator int

// Operators.
const (
	In Operator = iota + 1
	NotIn
	Contains
	StartsWith
	Greater
	GreaterOrEqual
	Less
	LessOrEqual
	MonthIn
	HasAny
)

// Condition compares one column. Values are int64, float64, string, bool, or
// time.Time.
type Condition struct {
	Column string
	Op     Operator
	Values []any
}

// Clause holds when at least one of its conditions holds.
type Clause []Condition

// Order sorts by one column.
type Order struct {
	Column     string
	Descending bool
}

// Request selects rows of one table.
type Request struct {
	Scope   Scope
	Where   []Clause
	OrderBy []Order
	// Columns to return; empty returns every column.
	Columns  []string
	Distinct bool
	// Limit and Offset select a page. Export ignores them.
	Limit     uint32
	Offset    uint64
	WithTotal bool
}

// Result is one page of rows. Cells are int64, float64, string, bool,
// time.Time, []int64, []string, or nil for a missing value.
type Result struct {
	Columns []string
	Rows    [][]any
	Total   uint64
}

// Reader reads build tables.
type Reader struct {
	db *chdb.DB
}

// NewReader returns a Reader over db.
func NewReader(db *chdb.DB) *Reader {
	return &Reader{db: db}
}

// Query returns one page of a table of a build.
func (r *Reader) Query(ctx context.Context, buildID string, table module.Table, request Request) (Result, error) {
	if request.Limit > MaxPageSize {
		return Result{}, fmt.Errorf("%w: page limit %d exceeds %d", ErrInvalid, request.Limit, MaxPageSize)
	}
	if request.Limit == 0 && !request.WithTotal {
		return Result{}, fmt.Errorf("%w: a query needs a page limit or a requested total", ErrInvalid)
	}
	statement, err := compile(table, request)
	if err != nil {
		return Result{}, err
	}
	result := Result{Columns: statement.columnNames()}

	runCount := func(qctx context.Context) (uint64, error) {
		var countSQL string
		if statement.distinct {
			countSQL = r.db.Render("SELECT count() FROM (SELECT "+statement.selectList()+statement.from(table)+")"+readSettings, buildID)
		} else {
			countSQL = r.db.Render("SELECT count()"+statement.from(table)+readSettings, buildID)
		}
		var total uint64
		if countErr := r.db.QueryRow(qctx, countSQL, statement.args...).Scan(&total); countErr != nil {
			return 0, fmt.Errorf("query %s: count: %w", table.Name, readError(countErr))
		}
		return total, nil
	}
	runPage := func(qctx context.Context) ([][]any, error) {
		pageSQL := r.db.Render(fmt.Sprintf("SELECT %s%s%s LIMIT %d OFFSET %d%s",
			statement.selectList(), statement.from(table), statement.orderBy, request.Limit, request.Offset, readSettings), buildID)
		rows, queryErr := r.db.Query(qctx, pageSQL, statement.args...)
		if queryErr != nil {
			return nil, fmt.Errorf("query %s: %w", table.Name, readError(queryErr))
		}
		defer rows.Close()
		scanner := statement.newScanner()
		out := make([][]any, 0, min(request.Limit, 64))
		for rows.Next() {
			row, scanErr := scanner.scan(rows.Scan)
			if scanErr != nil {
				return nil, fmt.Errorf("query %s: scan: %w", table.Name, scanErr)
			}
			out = append(out, row)
		}
		if rowsErr := rows.Err(); rowsErr != nil {
			return nil, fmt.Errorf("query %s: %w", table.Name, readError(rowsErr))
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

// Export passes every matching row to emit in the requested order, a batch at
// a time. emit must not retain the slice. Export stops at the first error
// emit returns.
func (r *Reader) Export(
	ctx context.Context,
	buildID string,
	table module.Table,
	request Request,
	emit func(columns []string, rows [][]any) error,
) error {
	statement, err := compile(table, request)
	if err != nil {
		return err
	}
	exportSQL := r.db.Render("SELECT "+statement.selectList()+statement.from(table)+statement.orderBy+readSettings, buildID)
	rows, err := r.db.Query(ctx, exportSQL, statement.args...)
	if err != nil {
		return fmt.Errorf("export %s: %w", table.Name, readError(err))
	}
	defer rows.Close()

	columns := statement.columnNames()
	scanner := statement.newScanner()
	batch := make([][]any, 0, exportBatchSize)
	for rows.Next() {
		row, scanErr := scanner.scan(rows.Scan)
		if scanErr != nil {
			return fmt.Errorf("export %s: scan: %w", table.Name, scanErr)
		}
		batch = append(batch, row)
		if len(batch) == exportBatchSize {
			if err = emit(columns, batch); err != nil {
				return err
			}
			batch = batch[:0]
		}
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("export %s: %w", table.Name, readError(err))
	}
	if len(batch) > 0 {
		return emit(columns, batch)
	}
	return nil
}

// statement is a compiled request: validated columns, conditions, and order.
type statement struct {
	// regions are those the caller is restricted to; empty for every region.
	regions  []int32
	columns  []module.Column
	distinct bool
	where    string
	orderBy  string
	args     []any
}

func compile(table module.Table, request Request) (*statement, error) {
	compiled := &statement{distinct: request.Distinct}

	if len(request.Columns) == 0 {
		compiled.columns = table.Columns
	}
	for _, name := range request.Columns {
		column, ok := table.Column(name)
		if !ok {
			return nil, fmt.Errorf("%w: table %s has no column %q", ErrInvalid, table.Name, name)
		}
		compiled.columns = append(compiled.columns, column)
	}

	var clauses []string
	scopeClause, err := compiled.scope(table, request.Scope)
	if err != nil {
		return nil, err
	}
	if scopeClause != "" {
		clauses = append(clauses, scopeClause)
	}
	for _, clause := range request.Where {
		if len(clause) == 0 {
			return nil, fmt.Errorf("%w: empty clause", ErrInvalid)
		}
		alternatives := make([]string, 0, len(clause))
		for _, condition := range clause {
			expression, conditionErr := compiled.condition(table, condition)
			if conditionErr != nil {
				return nil, conditionErr
			}
			alternatives = append(alternatives, expression)
		}
		clauses = append(clauses, "("+strings.Join(alternatives, " OR ")+")")
	}
	if len(clauses) > 0 {
		compiled.where = " WHERE " + strings.Join(clauses, " AND ")
	}

	if err = compiled.order(table, request); err != nil {
		return nil, err
	}
	return compiled, nil
}

// scope returns the condition that restricts the table to the caller's
// regions, or an error when the scope does not allow the table at all.
func (s *statement) scope(table module.Table, scope Scope) (string, error) {
	if !scope.AllRegions && len(scope.Regions) == 0 {
		return "", fmt.Errorf("%w: scope is required", ErrInvalid)
	}
	if scope.AllRegions {
		return "", nil
	}
	s.regions = scope.Regions
	switch {
	case table.Region != "":
		return chdb.QuoteIdent(table.Region) + " IN " + s.bind(scope.Regions), nil
	case table.Regions != "":
		return "hasAny(" + chdb.QuoteIdent(table.Regions) + ", " + s.bind(scope.Regions) + ")", nil
	case table.National:
		return "", nil
	default:
		return "", fmt.Errorf("%w: %s is not split by region and needs an all-regions scope", ErrScope, table.Name)
	}
}

func (s *statement) bind(value any) string {
	name := fmt.Sprintf("p%d", len(s.args))
	s.args = append(s.args, clickhouse.Named(name, value))
	return "@" + name
}

func (s *statement) condition(table module.Table, condition Condition) (string, error) {
	column, ok := table.Column(condition.Column)
	if !ok {
		return "", fmt.Errorf("%w: table %s has no column %q", ErrInvalid, table.Name, condition.Column)
	}
	expression, err := s.compare(column, chdb.QuoteIdent(column.Name), condition)
	if err != nil || table.Members == nil || len(s.regions) == 0 {
		return expression, err
	}
	value, ok := table.Members.Values[column.Name]
	if !ok {
		return expression, nil
	}
	visible, err := s.visibleMember(*table.Members, value, column, condition)
	if err != nil {
		return "", err
	}
	return "(" + expression + " AND " + visible + ")", nil
}

// visibleMember returns the SQL of a condition on a list that holds when it is
// met by a contract of the row in the caller's regions; see module.Members.
func (s *statement) visibleMember(
	members module.Members,
	value module.MemberValue,
	column module.Column,
	condition Condition,
) (string, error) {
	// A contract has one value where the row has a list.
	column.Kind = map[module.Kind]module.Kind{module.Integers: module.Integer, module.Texts: module.Text}[column.Kind]
	if condition.Op == HasAny {
		condition.Op = In
	}
	name := value.Expression
	if value.CompanyName {
		name = "name_ru"
	}
	expression, err := s.compare(column, name, condition)
	if err != nil {
		return "", err
	}
	if value.CompanyName {
		expression = value.Expression + " IN (SELECT bin FROM ${build}.companies WHERE " + expression + ")"
	}
	return "arrayExists(member -> member IN (SELECT " + chdb.QuoteIdent(members.Key) +
		" FROM ${build}.contracts WHERE region_id IN " + s.bind(s.regions) + " AND " + expression + "), " +
		chdb.QuoteIdent(members.List) + ")", nil
}

// compare returns the SQL of a condition on name, an expression of the
// column's kind: a table column, or a computed value of an aggregate.
func (s *statement) compare(column module.Column, name string, condition Condition) (string, error) {
	if len(condition.Values) == 0 {
		return "", fmt.Errorf("%w: condition on %s has no values", ErrInvalid, column.Name)
	}
	invalid := func() (string, error) {
		return "", fmt.Errorf("%w: operator %d does not apply to column %s", ErrInvalid, condition.Op, column.Name)
	}
	single := func() (any, error) {
		if len(condition.Values) != 1 {
			return nil, fmt.Errorf("%w: condition on %s takes exactly one value", ErrInvalid, column.Name)
		}
		return condition.Values[0], nil
	}

	switch condition.Op {
	case In, NotIn:
		values, err := valuesOf(column, condition.Values)
		if err != nil {
			return "", err
		}
		if condition.Op == NotIn {
			return name + " NOT IN " + s.bind(values), nil
		}
		return name + " IN " + s.bind(values), nil

	case Contains:
		value, err := single()
		text, isText := value.(string)
		if err != nil || !isText {
			return invalid()
		}
		switch column.Kind {
		case module.Text:
			return "positionCaseInsensitiveUTF8(" + name + ", " + s.bind(text) + ") > 0", nil
		case module.Texts:
			// On a list the condition holds when any element matches.
			return "arrayExists(x -> positionCaseInsensitiveUTF8(x, " + s.bind(text) + ") > 0, " + name + ")", nil
		default:
			return invalid()
		}

	case StartsWith:
		value, err := single()
		text, isText := value.(string)
		if err != nil || !isText {
			return invalid()
		}
		switch column.Kind {
		case module.Text:
			if isCaseInvariant(text) {
				// Skipping lowerUTF8 on digits/symbols preserves ClickHouse primary-key prefix pruning.
				return "startsWith(" + name + ", " + s.bind(text) + ")", nil
			}
			return "startsWith(lowerUTF8(" + name + "), lowerUTF8(" + s.bind(text) + "))", nil
		case module.Integer:
			return "startsWith(toString(" + name + "), " + s.bind(text) + ")", nil
		case module.Texts:
			if isCaseInvariant(text) {
				return "arrayExists(x -> startsWith(x, " + s.bind(text) + "), " + name + ")", nil
			}
			return "arrayExists(x -> startsWith(lowerUTF8(x), lowerUTF8(" + s.bind(text) + ")), " + name + ")", nil
		case module.Integers:
			return "arrayExists(x -> startsWith(toString(x), " + s.bind(text) + "), " + name + ")", nil
		default:
			return invalid()
		}

	case Greater, GreaterOrEqual, Less, LessOrEqual:
		value, err := single()
		if err != nil {
			return "", err
		}
		values, err := valuesOf(column, []any{value})
		if err != nil || (column.Kind != module.Integer && column.Kind != module.Number && column.Kind != module.Time) {
			return invalid()
		}
		operator := map[Operator]string{Greater: ">", GreaterOrEqual: ">=", Less: "<", LessOrEqual: "<="}[condition.Op]
		return name + " " + operator + " " + s.bind(first(values)), nil

	case MonthIn:
		if column.Kind != module.Time {
			return invalid()
		}
		months, err := valuesOf(module.Column{Name: column.Name, Kind: module.Integer}, condition.Values)
		if err != nil {
			return "", err
		}
		return "toMonth(toTimeZone(" + name + ", '" + calendarZone + "')) IN " + s.bind(months), nil

	case HasAny:
		var element module.Kind
		switch column.Kind {
		case module.Integers:
			element = module.Integer
		case module.Texts:
			element = module.Text
		default:
			return invalid()
		}
		values, err := valuesOf(module.Column{Name: column.Name, Kind: element}, condition.Values)
		if err != nil {
			return "", err
		}
		return "hasAny(" + name + ", " + s.bind(values) + ")", nil

	default:
		return "", fmt.Errorf("%w: unknown operator %d", ErrInvalid, condition.Op)
	}
}

// valuesOf converts condition values to a slice of the column's type, so a
// condition cannot compare a column with a value of another type.
func valuesOf(column module.Column, values []any) (any, error) {
	mismatch := func(value any) error {
		return fmt.Errorf("%w: value %v does not match column %s", ErrInvalid, value, column.Name)
	}
	switch column.Kind {
	case module.Integer:
		typed := make([]int64, 0, len(values))
		for _, value := range values {
			integer, ok := value.(int64)
			if !ok {
				return nil, mismatch(value)
			}
			typed = append(typed, integer)
		}
		return typed, nil
	case module.Number:
		typed := make([]float64, 0, len(values))
		for _, value := range values {
			switch number := value.(type) {
			case float64:
				typed = append(typed, number)
			case int64:
				typed = append(typed, float64(number))
			default:
				return nil, mismatch(value)
			}
		}
		return typed, nil
	case module.Text:
		typed := make([]string, 0, len(values))
		for _, value := range values {
			text, ok := value.(string)
			if !ok {
				return nil, mismatch(value)
			}
			typed = append(typed, text)
		}
		return typed, nil
	case module.Flag:
		typed := make([]bool, 0, len(values))
		for _, value := range values {
			flag, ok := value.(bool)
			if !ok {
				return nil, mismatch(value)
			}
			typed = append(typed, flag)
		}
		return typed, nil
	case module.Time:
		typed := make([]time.Time, 0, len(values))
		for _, value := range values {
			at, ok := value.(time.Time)
			if !ok {
				return nil, mismatch(value)
			}
			typed = append(typed, at)
		}
		return typed, nil
	default:
		return nil, fmt.Errorf("%w: column %s cannot be compared with a value", ErrInvalid, column.Name)
	}
}

// first returns the only element of a one-element typed slice.
func first(values any) any {
	switch typed := values.(type) {
	case []int64:
		return typed[0]
	case []float64:
		return typed[0]
	case []time.Time:
		return typed[0]
	default:
		return nil
	}
}

func (s *statement) order(table module.Table, request Request) error {
	selected := make(map[string]bool, len(s.columns))
	for _, column := range s.columns {
		selected[column.Name] = true
	}

	var terms []string
	ordered := make(map[string]bool)
	add := func(name string, descending bool) {
		if ordered[name] {
			return
		}
		ordered[name] = true
		direction := " ASC"
		if descending {
			direction = " DESC"
		}
		terms = append(terms, chdb.QuoteIdent(name)+direction)
	}

	for _, order := range request.OrderBy {
		column, ok := table.Column(order.Column)
		if !ok {
			return fmt.Errorf("%w: table %s has no column %q", ErrInvalid, table.Name, order.Column)
		}
		if column.Kind == module.Integers || column.Kind == module.Texts {
			return fmt.Errorf("%w: cannot sort by list column %s", ErrInvalid, column.Name)
		}
		if request.Distinct && !selected[column.Name] {
			return fmt.Errorf("%w: a distinct query can sort only by selected columns", ErrInvalid)
		}
		add(column.Name, order.Descending)
	}
	if request.Distinct {
		// Distinct rows are identified by the selected columns themselves.
		for _, column := range s.columns {
			if column.Kind != module.Integers && column.Kind != module.Texts {
				add(column.Name, false)
			}
		}
	} else {
		for _, name := range table.Key {
			add(name, false)
		}
	}
	if len(terms) > 0 {
		s.orderBy = " ORDER BY " + strings.Join(terms, ", ")
	}
	return nil
}

func (s *statement) columnNames() []string {
	names := make([]string, 0, len(s.columns))
	for _, column := range s.columns {
		names = append(names, column.Name)
	}
	return names
}

// selectList casts every column to the one storage type of its kind, so rows
// scan the same way whatever the table stores.
func (s *statement) selectList() string {
	expressions := make([]string, 0, len(s.columns))
	for _, column := range s.columns {
		name := chdb.QuoteIdent(column.Name)
		expressions = append(expressions, "CAST("+name+" AS "+storageTypes[column.Kind]+") AS "+name)
	}
	if s.distinct {
		return "DISTINCT " + strings.Join(expressions, ", ")
	}
	return strings.Join(expressions, ", ")
}

func (s *statement) from(table module.Table) string {
	database := "${build}."
	if table.InBase {
		database = "${base}."
	}
	return " FROM " + database + chdb.QuoteIdent(table.Name) + s.where
}

var storageTypes = map[module.Kind]string{
	module.Integer:  "Nullable(Int64)",
	module.Number:   "Nullable(Float64)",
	module.Text:     "Nullable(String)",
	module.Flag:     "Nullable(Bool)",
	module.Time:     "Nullable(DateTime64(3, 'UTC'))",
	module.Integers: "Array(Int64)",
	module.Texts:    "Array(String)",
}

// isCaseInvariant reports whether text has no case-varying characters (e.g.
// BIN digits, ENSTRU codes, punctuation), so startsWith without lowerUTF8 is
// semantically identical while allowing primary-key prefix pruning.
func isCaseInvariant(text string) bool {
	return strings.ToLower(text) == strings.ToUpper(text)
}

// rowScanner reuses destination pointer containers across rows of one query or
// export, avoiding per-row destination slice and wrapper allocations.
type rowScanner struct {
	destinations []any
}

func (s *statement) newScanner() *rowScanner {
	destinations := make([]any, len(s.columns))
	for i, column := range s.columns {
		switch column.Kind {
		case module.Integer:
			destinations[i] = new(*int64)
		case module.Number:
			destinations[i] = new(*float64)
		case module.Text:
			destinations[i] = new(*string)
		case module.Flag:
			destinations[i] = new(*bool)
		case module.Time:
			destinations[i] = new(*time.Time)
		case module.Integers:
			destinations[i] = new([]int64)
		case module.Texts:
			destinations[i] = new([]string)
		}
	}
	return &rowScanner{destinations: destinations}
}

// scan reads one row into cells of the Go type of each column's kind.
func (sc *rowScanner) scan(scanRow func(dest ...any) error) ([]any, error) {
	for _, destination := range sc.destinations {
		switch value := destination.(type) {
		case **int64:
			*value = nil
		case **float64:
			*value = nil
		case **string:
			*value = nil
		case **bool:
			*value = nil
		case **time.Time:
			*value = nil
		case *[]int64:
			*value = nil
		case *[]string:
			*value = nil
		}
	}
	if err := scanRow(sc.destinations...); err != nil {
		return nil, err
	}

	cells := make([]any, len(sc.destinations))
	for i, destination := range sc.destinations {
		switch value := destination.(type) {
		case **int64:
			if *value != nil {
				cells[i] = **value
			}
		case **float64:
			if *value != nil {
				cells[i] = **value
			}
		case **string:
			if *value != nil {
				cells[i] = **value
			}
		case **bool:
			if *value != nil {
				cells[i] = **value
			}
		case **time.Time:
			if *value != nil {
				cells[i] = **value
			}
		case *[]int64:
			cells[i] = *value
		case *[]string:
			cells[i] = *value
		}
	}
	return cells, nil
}
