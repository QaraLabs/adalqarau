// Package chdb owns the ClickHouse connection, the schema of the base
// database, and the naming of per-build databases.
package chdb

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

// Options locate a ClickHouse server and the base database the analytics service owns on it.
type Options struct {
	Addr     string
	Username string
	Password string
	// Database is the base database. It holds ingested facts and the build
	// registry; each build lives in its own database prefixed with this name.
	Database string
}

// DB is a connection pool bound to the base database.
type DB struct {
	driver.Conn
	base string
}

var databaseNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// Open creates the base database when it is missing and returns a pool whose
// unqualified table names resolve to it.
func Open(ctx context.Context, opts Options) (*DB, error) {
	if !databaseNamePattern.MatchString(opts.Database) {
		return nil, fmt.Errorf("open clickhouse: invalid database name %q", opts.Database)
	}

	admin, err := connect(opts, "default")
	if err != nil {
		return nil, fmt.Errorf("open clickhouse: %w", err)
	}
	createErr := admin.Exec(ctx, "CREATE DATABASE IF NOT EXISTS "+QuoteIdent(opts.Database))
	closeErr := admin.Close()
	if createErr != nil {
		return nil, fmt.Errorf("open clickhouse: create database: %w", createErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("open clickhouse: close admin connection: %w", closeErr)
	}

	conn, err := connect(opts, opts.Database)
	if err != nil {
		return nil, fmt.Errorf("open clickhouse: %w", err)
	}
	if err = conn.Ping(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("open clickhouse: ping: %w", err)
	}
	return &DB{Conn: conn, base: opts.Database}, nil
}

func connect(opts Options, database string) (driver.Conn, error) {
	return clickhouse.Open(&clickhouse.Options{
		Addr: []string{opts.Addr},
		Auth: clickhouse.Auth{
			Database: database,
			Username: opts.Username,
			Password: opts.Password,
		},
		DialTimeout:     5 * time.Second,
		ReadTimeout:     15 * time.Minute,
		MaxOpenConns:    16,
		MaxIdleConns:    8,
		ConnMaxLifetime: time.Hour,
		Compression:     &clickhouse.Compression{Method: clickhouse.CompressionLZ4},
	})
}

// Base returns the quoted name of the base database.
func (db *DB) Base() string {
	return QuoteIdent(db.base)
}

// BuildDatabase returns the unquoted name of the database that holds a build.
// The build identifier must already be validated.
func (db *DB) BuildDatabase(buildID string) string {
	return db.base + "_build_" + buildID
}

// Render substitutes ${base} and ${build} in a SQL template with quoted
// database names. Values never go through Render; they are bound as query
// parameters.
func (db *DB) Render(sql, buildID string) string {
	return strings.NewReplacer(
		"${base}", db.Base(),
		"${build}", QuoteIdent(db.BuildDatabase(buildID)),
	).Replace(sql)
}

// QuoteIdent quotes an identifier for use in SQL text.
func QuoteIdent(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
