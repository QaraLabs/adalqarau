package module

import (
	"context"
	"strings"
	"testing"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/ingest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/snapshot"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const batchedSQL = `-- One row per contract, computed one range of contracts at a time.
CREATE OR REPLACE TABLE ${build}.batched
ENGINE = MergeTree
ORDER BY id
AS
SELECT id, contract_sum * @factor AS scaled
FROM ${build}.contracts
WHERE id BETWEEN @contract_from AND @contract_to;`

func TestBatchedStatementCoversEveryContractOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := chtest.Open(t)

	var contracts []*analyticsv1.ContractSnapshot
	for id := int64(1); id <= 25; id++ {
		contracts = append(contracts, &analyticsv1.ContractSnapshot{
			Contract: &analyticsv1.Contract{Id: id, RootId: id, ContractSum: float64(id)},
		})
	}
	if err := ingest.NewStore(db).Contracts(ctx, contracts); err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if err := db.Exec(ctx, db.Render("CREATE DATABASE ${build}", "b")); err != nil {
		t.Fatalf("create build: %v", err)
	}
	if _, err := snapshot.Run(ctx, db, "b"); err != nil {
		t.Fatalf("snapshot: %v", err)
	}

	m := Module{Name: "batched", Params: []string{"factor"}, SQL: batchedSQL, Tables: []Table{{
		Name: "batched", Key: []string{"id"}, Columns: []Column{{Name: "id", Kind: Integer}},
	}}}
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	// Batches of four contracts cut 25 contracts into several ranges.
	if err := m.runSQL(ctx, db, "b", map[string]float64{"factor": 2}, 4); err != nil {
		t.Fatalf("run: %v", err)
	}
	var rows, distinct, sum uint64
	row := db.QueryRow(ctx, db.Render("SELECT count(), uniqExact(id), toUInt64(sum(scaled)) FROM ${build}.batched", "b"))
	if err := row.Scan(&rows, &distinct, &sum); err != nil {
		t.Fatal(err)
	}
	if rows != 25 || distinct != 25 || sum != 2*325 {
		t.Errorf("batched table has %d rows, %d contracts, sum %d; want 25, 25, 650", rows, distinct, sum)
	}
}

func TestBatchedStatementMustCreateATable(t *testing.T) {
	t.Parallel()
	m := Module{
		Name: "wrong",
		SQL:  "INSERT INTO ${build}.x SELECT id FROM ${build}.contracts WHERE id BETWEEN @contract_from AND @contract_to;",
		Tables: []Table{{
			Name: "x", Key: []string{"id"}, Columns: []Column{{Name: "id", Kind: Integer}},
		}},
	}
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "contract range") {
		t.Errorf("Validate() = %v, want an error about the contract range", err)
	}
	m.SQL = strings.Replace(batchedSQL, "@factor", "1", 1)
	m.Params = []string{"contract_from"}
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Errorf("Validate() = %v, want an error about reserved parameters", err)
	}
}
