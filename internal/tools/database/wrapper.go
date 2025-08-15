package database

import (
	"context"

	"github.com/DACA-Project/daca-api/internal/tools/context/ctx_timeout"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool wraps pgxpool.Pool with automatic timeout handling.
type Pool struct {
	pool *pgxpool.Pool
}

// Ensure Pool implements DBPool interface.
var _ DBPool = (*Pool)(nil)

// NewPool creates a new wrapped database pool.
func NewPool(pool *pgxpool.Pool) *Pool {
	return &Pool{pool: pool}
}

// Query executes a query with automatic timeout.
// The returned rows must be closed by the caller.
func (p *Pool) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	//nolint:sqlclosecheck // rows are intentionally returned; the caller must close them.
	return p.pool.Query(
		ctxWithTimeout,
		sql,
		args...)
}

// QueryRow executes a query that returns at most one row with automatic timeout.
func (p *Pool) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	return p.pool.QueryRow(ctxWithTimeout, sql, args...)
}

// Exec executes a query without returning any rows with automatic timeout.
func (p *Pool) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	return p.pool.Exec(ctxWithTimeout, sql, args...)
}

// Begin starts a transaction with automatic timeout.
func (p *Pool) Begin(ctx context.Context) (pgx.Tx, error) {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	return p.pool.Begin(ctxWithTimeout)
}

// BeginTx starts a transaction with transaction options and automatic timeout.
func (p *Pool) BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error) {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	return p.pool.BeginTx(ctxWithTimeout, txOptions)
}

// Close closes the underlying pool.
func (p *Pool) Close() {
	p.pool.Close()
}

// Stat returns statistics about the pool.
func (p *Pool) Stat() *pgxpool.Stat {
	return p.pool.Stat()
}

// Ping verifies the connection is still alive.
func (p *Pool) Ping(ctx context.Context) error {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	return p.pool.Ping(ctxWithTimeout)
}

// Acquire acquires a connection from the pool.
func (p *Pool) Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	return p.pool.Acquire(ctxWithTimeout)
}

// AcquireFunc acquires a connection and calls f with that connection.
func (p *Pool) AcquireFunc(ctx context.Context, f func(*pgxpool.Conn) error) error {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	return p.pool.AcquireFunc(ctxWithTimeout, f)
}

// AcquireAllIdle acquires all idle connections.
func (p *Pool) AcquireAllIdle(ctx context.Context) []*pgxpool.Conn {
	ctxWithTimeout, cancel := ctx_timeout.WithDatabaseTimeout(ctx)
	defer cancel()
	return p.pool.AcquireAllIdle(ctxWithTimeout)
}

// Reset closes all connections in the pool and reopens them.
func (p *Pool) Reset() {
	p.pool.Reset()
}

// Config returns the pool configuration.
func (p *Pool) Config() *pgxpool.Config {
	return p.pool.Config()
}

// Unwrap returns the underlying pgxpool.Pool for compatibility with legacy code.
func (p *Pool) Unwrap() *pgxpool.Pool {
	return p.pool
}
