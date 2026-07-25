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

func (c *migrationParserConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c *migrationParserConn) Close() error                        { return nil }
func (c *migrationParserConn) Begin() (driver.Tx, error)           { return migrationParserTx{}, nil }

func (c *migrationParserConn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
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

func (migrationParserTx) Commit() error   { return nil }
func (migrationParserTx) Rollback() error { return nil }

func TestBaselineExecutesAsOneTransactionalStatementWithPinnedGoose(t *testing.T) {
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
		t.Fatalf("create Goose migration provider: %v", err)
	}

	if _, applyErr := provider.ApplyVersion(t.Context(), baselineVersion, true); applyErr != nil {
		t.Fatalf("parse baseline Up: %v", applyErr)
	}
	statements := recorder.snapshot()
	if len(statements) != 1 {
		t.Fatalf("baseline Up executed %d statements, want one transaction-bound statement", len(statements))
	}
	up := statements[0]
	for _, required := range []string{
		"baseline can only initialize a fresh database",
		"CREATE SCHEMA indicators",
		"CREATE SCHEMA partnerships",
		"CREATE FUNCTION indicators.process_anomalous_prices",
		"CREATE FUNCTION public.complete_e2e_run_recovery",
		"CREATE FUNCTION partnerships.guard_joint_bidders_staging_mutation",
		"REFRESH MATERIALIZED VIEW public.mv_company_risk",
	} {
		if !strings.Contains(up, required) {
			t.Errorf("baseline statement is missing %q", required)
		}
	}
	if strings.Contains(up, "CONCURRENTLY") {
		t.Error("transactional baseline contains concurrent index DDL")
	}

	if _, applyErr := provider.ApplyVersion(t.Context(), baselineVersion, false); applyErr != nil {
		t.Fatalf("parse baseline Down: %v", applyErr)
	}
	statements = recorder.snapshot()
	if got := strings.TrimSpace(statements[len(statements)-1]); got != "SELECT 1;" {
		t.Fatalf("baseline Down statement = %q, want explicit no-op", got)
	}
}
