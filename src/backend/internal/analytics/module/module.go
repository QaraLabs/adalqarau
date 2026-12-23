// Package module defines what an indicator contributes to the analytics service: a build step
// that computes tables, and the declaration of those tables for readers.
//
// A module is data, not wiring. Adding an indicator means adding a package
// with a Module value and listing it in internal/modules; the build service
// and the read service pick it up from there.
package module

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
)

// ErrInvalid marks a step request the caller must fix before retrying.
var ErrInvalid = errors.New("invalid step request")

// The parameters a batched statement is bound to; see Module.SQL.
const (
	paramContractFrom = "contract_from"
	paramContractTo   = "contract_to"
)

// createTable matches the head of a statement that creates a build table.
var createTable = regexp.MustCompile(`CREATE OR REPLACE TABLE \$\{build\}\.(\w+)\b`)

// Kind is the type of a column as readers see it.
type Kind int

// Column kinds.
const (
	Integer Kind = iota + 1
	Number
	Text
	Flag
	Time
	Integers
	Texts
)

// Column is one column of a table.
type Column struct {
	Name string
	Kind Kind
}

// Table declares a table of the build that callers may read. Readers accept
// only declared tables and columns, so the declaration is the complete read
// surface of a module.
type Table struct {
	Name    string
	Columns []Column
	// Region names the column holding a row's region. Reads are restricted to
	// the caller's regions through it. Empty for a table whose rows do not
	// belong to one region.
	Region string
	// Regions names a list column holding every region a row belongs to, for
	// rows that span regions, such as a signal built from contracts of
	// several. A caller sees the row when any of them is in its scope. Set
	// either Region or Regions, not both.
	Regions string
	// Members declares the contracts behind the row's lists. Set it for a table
	// whose rows can name contracts of other regions than those a row is read
	// by; see Members.
	Members *Members
	// InBase marks a table of the base database rather than of a build: it
	// spans builds and is appended to by Publish. Readers always read its
	// current content.
	InBase bool
	// National lets callers restricted to some regions read a table without a
	// region column. Set it only for data every analyst may see in full, such
	// as country-wide totals. Without it such a table needs an all-regions
	// scope.
	National bool
	// Key orders rows uniquely. It is appended to every sort so pages are
	// stable.
	Key []string
	// UniqueID names an integer column that identifies a row to callers, for
	// links, searches, and export cursors. Such identifiers are hashes of the
	// natural key, so two rows can collide in principle; the step fails if
	// they do, rather than publishing two rows under one identifier.
	UniqueID string
}

// Members tells which contracts a row's lists were collected from. A caller
// restricted to some regions can read a row through one of its contracts while
// others lie outside those regions. A condition of such a caller on a list
// holds only when a contract the caller may see meets it, because a match
// through any other would tell that the hidden contract exists.
type Members struct {
	// List is the row's list of identifiers, and Key the column of contracts
	// they are values of: the contract's own or its tender's.
	List, Key string
	// Values tells for every list column of the table, List included, which
	// value of a contract it holds.
	Values map[string]MemberValue
}

// MemberValue is the value of one contract behind an element of a list column.
type MemberValue struct {
	// Expression is SQL over the columns of contracts.
	Expression string
	// CompanyName means that the list holds the Russian short name of the
	// company whose BIN Expression gives.
	CompanyName bool
}

// Column returns the declared column with the given name.
func (t Table) Column(name string) (Column, bool) {
	for _, column := range t.Columns {
		if column.Name == name {
			return column, true
		}
	}
	return Column{}, false
}

// Module is one indicator or projection.
type Module struct {
	// Name is the step name in the build registry.
	Name string
	// Requires lists modules whose tables this one reads. Every module reads
	// the frozen facts, so the snapshot step is always required.
	Requires []string
	// Params are the names of the business parameters the step needs. In SQL
	// they are written as @name.
	Params []string
	// SQL computes the module's tables in the build database. Statements end
	// with a semicolon at the end of a line and run in order. Each must
	// replace its output (CREATE OR REPLACE TABLE), because steps are retried.
	// ${build} and ${base} stand for the build and base databases.
	//
	// A statement that names @contract_from and @contract_to is computed one
	// range of contract identifiers at a time, with each range bound to those
	// two parameters (inclusive); the ranges together cover every identifier.
	// Use it for a table whose rows each belong to one contract, when
	// computing the table at once would hold something for every contract of
	// history: the statement selects the rows of the contracts in the range,
	// and should restrict every table stored by contract to the range too.
	// Such a statement must be written as CREATE OR REPLACE TABLE
	// ${build}.<name> ... AS, with AS on a line of its own: the table is
	// created empty and filled by one insert per range.
	SQL string
	// Run computes the module in Go when one pass of SQL is not enough, for
	// example when the work has to be batched to fit in memory. It replaces
	// SQL.
	Run func(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64) error
	// Tables are the tables the step produces for readers. The first one is
	// the module's main table; its row count is reported as the step result.
	Tables []Table
	// Publish is SQL run when a build is published, before queries can see
	// it, to append to base tables what must outlive the build. @build_id
	// and @published_at are bound. It must be safe to run twice for one
	// build. The base tables it writes are created by schema files in
	// internal/analytics/chdb/schema.
	Publish string
}

// Validate reports a declaration mistake. It runs at startup so a broken
// module fails the process instead of a nightly build.
func (m Module) Validate() error {
	if m.Name == "" {
		return errors.New("module has no name")
	}
	if (m.SQL == "") == (m.Run == nil) {
		return fmt.Errorf("module %s must have exactly one of SQL and Run", m.Name)
	}
	if len(m.Tables) == 0 || m.Tables[0].InBase {
		return fmt.Errorf("module %s needs a main table in the build", m.Name)
	}
	if slices.Contains(m.Params, paramContractFrom) || slices.Contains(m.Params, paramContractTo) {
		return fmt.Errorf("module %s: parameters %s and %s are reserved for batches", m.Name, paramContractFrom, paramContractTo)
	}
	for i, statement := range chdb.SplitStatements(m.SQL) {
		if _, ok := splitBatched(statement); !ok && isBatched(statement) {
			return fmt.Errorf("module %s: statement %d names a contract range but is not CREATE OR REPLACE TABLE ... AS", m.Name, i+1)
		}
	}
	for _, table := range m.Tables {
		if table.Name == "" || len(table.Columns) == 0 || len(table.Key) == 0 {
			return fmt.Errorf("module %s: table %q needs a name, columns, and a key", m.Name, table.Name)
		}
		for _, name := range append(slices.Clone(table.Key), table.Region, table.Regions, table.UniqueID) {
			if name == "" {
				continue
			}
			if _, ok := table.Column(name); !ok {
				return fmt.Errorf("module %s: table %s has no column %q", m.Name, table.Name, name)
			}
		}
		if regions, ok := table.Column(table.Regions); ok && regions.Kind != Integers {
			return fmt.Errorf("module %s: table %s: regions column %s must be a list of integers", m.Name, table.Name, table.Regions)
		}
		if err := table.validateMembers(); err != nil {
			return fmt.Errorf("module %s: table %s: %w", m.Name, table.Name, err)
		}
		regional := table.Region != "" || table.Regions != ""
		if (table.Region != "" && table.Regions != "") || (regional && table.National) {
			return fmt.Errorf("module %s: table %s must be scoped by one region column, a regions list, or be national", m.Name, table.Name)
		}
	}
	return nil
}

// validateMembers reports a list column whose contracts are not declared: a
// condition on it would not be restricted to what the caller may see.
func (t Table) validateMembers() error {
	if t.Members == nil {
		return nil
	}
	if _, ok := t.Members.Values[t.Members.List]; !ok || t.Members.Key == "" {
		return errors.New("members need a list among their values and a key")
	}
	for name := range t.Members.Values {
		if _, ok := t.Column(name); !ok {
			return fmt.Errorf("members name no column %q", name)
		}
	}
	for _, column := range t.Columns {
		if _, ok := t.Members.Values[column.Name]; ok != (column.Kind == Integers || column.Kind == Texts) {
			return fmt.Errorf("members must name the list columns and no other: %s", column.Name)
		}
	}
	return nil
}

// Compute runs the module's step in a build and returns the row count of its
// main table.
func (m Module) Compute(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64) (uint64, error) {
	if err := m.checkParams(params); err != nil {
		return 0, err
	}

	if m.Run != nil {
		if err := m.Run(ctx, db, buildID, params); err != nil {
			return 0, fmt.Errorf("compute %s: %w", m.Name, err)
		}
	} else if err := m.runSQL(ctx, db, buildID, params, chdb.BatchSize); err != nil {
		return 0, fmt.Errorf("compute %s: %w", m.Name, err)
	}

	for _, table := range m.Tables {
		if table.UniqueID == "" {
			continue
		}
		var repeated uint64
		check := db.Render(fmt.Sprintf("SELECT toUInt64(count() - uniqExact(%s)) FROM ${build}.%s",
			chdb.QuoteIdent(table.UniqueID), chdb.QuoteIdent(table.Name)), buildID)
		if err := db.QueryRow(ctx, check).Scan(&repeated); err != nil {
			return 0, fmt.Errorf("compute %s: check identifiers of %s: %w", m.Name, table.Name, err)
		}
		if repeated > 0 {
			return 0, fmt.Errorf("compute %s: %d rows of %s share an identifier with another row", m.Name, repeated, table.Name)
		}
	}

	var rows uint64
	count := db.Render("SELECT count() FROM ${build}."+chdb.QuoteIdent(m.Tables[0].Name), buildID)
	if err := db.QueryRow(ctx, count).Scan(&rows); err != nil {
		return 0, fmt.Errorf("compute %s: count rows: %w", m.Name, err)
	}
	return rows, nil
}

// runSQL runs the module's statements, a batched one in batches of about
// batch contracts.
func (m Module) runSQL(ctx context.Context, db *chdb.DB, buildID string, params map[string]float64, batch uint64) error {
	args := make([]any, 0, len(params)+2)
	for _, name := range m.Params {
		args = append(args, clickhouse.Named(name, params[name]))
	}
	var ranges []chdb.KeyRange
	for i, statement := range chdb.SplitStatements(m.SQL) {
		batched, ok := splitBatched(statement)
		if !ok {
			if err := db.Exec(ctx, db.Render(statement, buildID), args...); err != nil {
				return fmt.Errorf("statement %d: %w", i+1, err)
			}
			continue
		}
		if ranges == nil {
			var err error
			ranges, err = db.KeyRanges(ctx, db.Render("${build}.contracts", buildID), "id", batch)
			if err != nil {
				return fmt.Errorf("statement %d: %w", i+1, err)
			}
		}
		bind := func(r chdb.KeyRange) []any {
			return append(slices.Clip(args), clickhouse.Named(paramContractFrom, r.From), clickhouse.Named(paramContractTo, r.To))
		}
		// The empty table takes its columns from the query, which is analysed
		// but not run.
		if err := db.Exec(ctx, db.Render(batched.create, buildID), bind(ranges[0])...); err != nil {
			return fmt.Errorf("statement %d: create: %w", i+1, err)
		}
		for _, r := range ranges {
			if err := db.Exec(ctx, db.Render(batched.insert, buildID), bind(r)...); err != nil {
				return fmt.Errorf("statement %d: contracts %d to %d: %w", i+1, r.From, r.To, err)
			}
		}
	}
	return nil
}

// batchedStatement is a statement computed one contract range at a time: the
// statement that creates its table empty, and the insert of one range.
type batchedStatement struct {
	create, insert string
}

func isBatched(statement string) bool {
	return strings.Contains(statement, "@"+paramContractFrom) || strings.Contains(statement, "@"+paramContractTo)
}

// splitBatched turns a batched CREATE OR REPLACE TABLE ... AS statement into
// its create and insert statements. It reports false for a statement that
// is not batched or not written in that form.
func splitBatched(statement string) (batchedStatement, bool) {
	if !isBatched(statement) {
		return batchedStatement{}, false
	}
	lines := strings.Split(statement, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) != "AS" {
			continue
		}
		head := strings.Join(lines[:i], "\n")
		query := strings.Join(lines[i+1:], "\n")
		table := createTable.FindStringSubmatch(head)
		if table == nil {
			return batchedStatement{}, false
		}
		return batchedStatement{
			create: head + "\nEMPTY AS\n" + query,
			insert: "INSERT INTO ${build}." + table[1] + "\n" + query,
		}, true
	}
	return batchedStatement{}, false
}

func (m Module) checkParams(params map[string]float64) error {
	given := make([]string, 0, len(params))
	for name := range params {
		given = append(given, name)
	}
	sort.Strings(given)
	want := slices.Clone(m.Params)
	sort.Strings(want)
	if !slices.Equal(given, want) {
		return fmt.Errorf("%w: step %s takes parameters %v, got %v", ErrInvalid, m.Name, want, given)
	}
	return nil
}

// RunPublish runs the module's Publish SQL for a build.
func (m Module) RunPublish(ctx context.Context, db *chdb.DB, buildID string, publishedAt time.Time) error {
	args := []any{clickhouse.Named("build_id", buildID), clickhouse.Named("published_at", publishedAt)}
	for i, statement := range chdb.SplitStatements(m.Publish) {
		if err := db.Exec(ctx, db.Render(statement, buildID), args...); err != nil {
			return fmt.Errorf("publish %s: statement %d: %w", m.Name, i+1, err)
		}
	}
	return nil
}
