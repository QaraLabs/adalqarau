package migrations

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/pressly/goose/v3"
)

const migrationParserDriverName = "adalqarau_goose_parser_test"

type migrationStatementRecorder struct {
	mu         sync.Mutex
	statements []string
}

func (r *migrationStatementRecorder) record(statement string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.statements = append(r.statements, statement)
}

func (r *migrationStatementRecorder) reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.statements = nil
}

func (r *migrationStatementRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.statements...)
}

type migrationParserDriver struct {
	recorder *migrationStatementRecorder
}

func (d *migrationParserDriver) Open(string) (driver.Conn, error) {
	return &migrationParserConn{recorder: d.recorder}, nil
}

type migrationParserConn struct {
	recorder *migrationStatementRecorder
}

func (c *migrationParserConn) Prepare(string) (driver.Stmt, error) {
	return nil, driver.ErrSkip
}

func (c *migrationParserConn) Close() error {
	return nil
}

func (c *migrationParserConn) Begin() (driver.Tx, error) {
	return migrationParserTx{}, nil
}

func (c *migrationParserConn) BeginTx(
	ctx context.Context,
	_ driver.TxOptions,
) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return migrationParserTx{}, nil
}

func (c *migrationParserConn) ExecContext(
	ctx context.Context,
	query string,
	_ []driver.NamedValue,
) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.recorder.record(query)
	return driver.RowsAffected(0), nil
}

type migrationParserTx struct{}

func (migrationParserTx) Commit() error {
	return nil
}

func (migrationParserTx) Rollback() error {
	return nil
}

func TestNewSQLMigrationsExecuteAsCompleteStatementsWithPinnedGoose(t *testing.T) {
	recorder := &migrationStatementRecorder{}
	sql.Register(migrationParserDriverName, &migrationParserDriver{recorder: recorder})
	database, err := sql.Open(migrationParserDriverName, "")
	if err != nil {
		t.Fatalf("open parser recorder: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("close parser recorder: %v", closeErr)
		}
	})

	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		database,
		os.DirFS("../../../migrations"),
		goose.WithDisableVersioning(true),
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		t.Fatalf("create Goose v3.27 migration provider: %v", err)
	}

	tests := []struct {
		version      int64
		wantDOBlocks int
	}{
		{version: 20260630160000, wantDOBlocks: 1},
		{version: 20260716130000, wantDOBlocks: 2},
		{version: 20260716130001, wantDOBlocks: 1},
		{version: 20260716130002, wantDOBlocks: 1},
		{version: 20260716130400, wantDOBlocks: 2},
		{version: 20260716130500, wantDOBlocks: 2},
		{version: 20260716131000, wantDOBlocks: 1},
		{version: 20260716150000, wantDOBlocks: 2},
		{version: 20260716151000, wantDOBlocks: 2},
		{version: 20260716152000, wantDOBlocks: 2},
		{version: 20260722100000, wantDOBlocks: 3},
		{version: 20260722110000, wantDOBlocks: 1},
		{version: 20260722130000, wantDOBlocks: 2},
		{version: 20260722131000, wantDOBlocks: 1},
		{version: 20260722140000, wantDOBlocks: 2},
		{version: 20260722230000, wantDOBlocks: 2},
		{version: 20260723010000, wantDOBlocks: 2},
	}
	for _, test := range tests {
		recorder.reset()
		if _, applyErr := provider.ApplyVersion(t.Context(), test.version, true); applyErr != nil {
			t.Fatalf("parse and execute up migration %d: %v", test.version, applyErr)
		}

		gotDOBlocks := 0
		for _, statement := range recorder.snapshot() {
			if !strings.Contains(statement, "DO $$") {
				continue
			}
			gotDOBlocks++
			if !strings.HasSuffix(strings.TrimSpace(statement), "$$;") {
				t.Errorf("migration %d has a split DO block: %q", test.version, statement)
			}
		}
		if gotDOBlocks != test.wantDOBlocks {
			t.Errorf(
				"migration %d executed %d complete DO blocks, want %d",
				test.version,
				gotDOBlocks,
				test.wantDOBlocks,
			)
		}

		recorder.reset()
		if _, applyErr := provider.ApplyVersion(t.Context(), test.version, false); applyErr != nil {
			t.Fatalf("parse and execute down migration %d: %v", test.version, applyErr)
		}
	}
}
