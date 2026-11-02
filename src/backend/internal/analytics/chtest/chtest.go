// Package chtest gives integration tests a migrated analytics database on a real
// ClickHouse server.
package chtest

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/clickhouse"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
)

// Image is the ClickHouse version tests run against. Keep it equal to the
// version the compose files deploy.
const Image = "clickhouse/clickhouse-server:25.8"

const (
	username = "procurement"
	password = "procurement-test"
)

var (
	startOnce sync.Once
	addr      string
	startErr  error
	sequence  atomic.Uint64
)

// Options returns connection options for a database no other test uses. The
// server is a container shared by the test binary, or the server at
// ANALYTICS_TEST_CLICKHOUSE_ADDR when that is set. Tests are skipped in -short
// mode because they need Docker.
func Options(t *testing.T) chdb.Options {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test: needs ClickHouse")
	}
	startOnce.Do(start)
	if startErr != nil {
		t.Fatalf("start clickhouse: %v", startErr)
	}
	return chdb.Options{
		Addr:     addr,
		Username: username,
		Password: password,
		Database: fmt.Sprintf("t%d_%d", time.Now().UnixNano()%1_000_000_000, sequence.Add(1)),
	}
}

// Open returns a migrated database no other test uses.
func Open(t *testing.T) *chdb.DB {
	t.Helper()
	ctx := context.Background()
	db, err := chdb.Open(ctx, Options(t))
	if err != nil {
		t.Fatalf("open clickhouse: %v", err)
	}
	t.Cleanup(func() {
		// Every test gets its own database; dropping it keeps a long-lived
		// test server from accumulating thousands of them.
		dropCtx := context.WithoutCancel(ctx)
		_ = db.Exec(dropCtx, "DROP DATABASE IF EXISTS "+db.Base()+" SYNC")
		_ = db.Exec(dropCtx, "DROP DATABASE IF EXISTS "+chdb.QuoteIdent(db.BuildDatabase("t"))+" SYNC")
		_ = db.Close()
	})
	if err = db.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func start() {
	if external := os.Getenv("ANALYTICS_TEST_CLICKHOUSE_ADDR"); external != "" {
		addr = external
		return
	}
	ctx := context.Background()
	container, err := clickhouse.Run(ctx, Image,
		clickhouse.WithUsername(username),
		clickhouse.WithPassword(password),
	)
	if err != nil {
		startErr = err
		return
	}
	// The container is not terminated here: it outlives individual tests and
	// the testcontainers reaper removes it when the test binary exits.
	addr, startErr = container.ConnectionHost(ctx)
}
