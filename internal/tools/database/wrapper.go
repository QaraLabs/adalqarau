package database

import (
	"context"

	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool wraps pgxpool.Pool.
type Pool struct {
	pool *pgxpool.Pool
}

// Ensure Pool implements DBPool interface.
var _ DBPool = (*Pool)(nil)

// NewPool creates a new wrapped database pool.
func NewPool(pool *pgxpool.Pool) *Pool {
	return &Pool{pool: pool}
}

// Query executes a query.
// The returned rows must be closed by the caller.
func (p *Pool) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	//nolint:sqlclosecheck // rows are intentionally returned; the caller must close them.
	return p.pool.Query(ctx, sql, args...)
}

// QueryRow executes a query that returns at most one row.
func (p *Pool) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return p.pool.QueryRow(ctx, sql, args...)
}

// Exec executes a query without returning any rows.
func (p *Pool) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return p.pool.Exec(ctx, sql, args...)
}

// Select executes a query and scans the result into dst.
// dst should be a pointer to a slice or a pointer to a struct.
func (p *Pool) Select(ctx context.Context, dst any, query string, args ...any) error {
	return pgxscan.Select(ctx, p.pool, dst, query, args...)
}

// Begin starts a transaction.
func (p *Pool) Begin(ctx context.Context) (pgx.Tx, error) {
	return p.pool.Begin(ctx)
}

// BeginTx starts a transaction with transaction options.
func (p *Pool) BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error) {
	return p.pool.BeginTx(ctx, txOptions)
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
	return p.pool.Ping(ctx)
}

// Acquire acquires a connection from the pool.
func (p *Pool) Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	return p.pool.Acquire(ctx)
}

// AcquireFunc acquires a connection and calls f with that connection.
func (p *Pool) AcquireFunc(ctx context.Context, f func(*pgxpool.Conn) error) error {
	return p.pool.AcquireFunc(ctx, f)
}

// AcquireAllIdle acquires all idle connections.
func (p *Pool) AcquireAllIdle(ctx context.Context) []*pgxpool.Conn {
	return p.pool.AcquireAllIdle(ctx)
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
