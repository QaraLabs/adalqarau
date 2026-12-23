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

func TestMembersMustNameEveryListColumn(t *testing.T) {
	t.Parallel()
	const table = "CREATE OR REPLACE TABLE ${build}.x ENGINE = MergeTree ORDER BY id AS SELECT 1 AS id;"
	columns := []Column{
		{Name: "id", Kind: Integer}, {Name: "contract_ids", Kind: Integers}, {Name: "numbers", Kind: Texts},
	}
	id, number := MemberValue{Expression: "id"}, MemberValue{Expression: "number"}
	tests := []struct {
		name    string
		members Members
		want    string
	}{
		{"every list", Members{List: "contract_ids", Key: "id", Values: map[string]MemberValue{"contract_ids": id, "numbers": number}}, ""},
		{"a list is missing", Members{List: "contract_ids", Key: "id", Values: map[string]MemberValue{"contract_ids": id}}, "numbers"},
		{"not a list", Members{List: "contract_ids", Key: "id", Values: map[string]MemberValue{"contract_ids": id, "numbers": number, "id": id}}, "id"},
		{"no such column", Members{List: "contract_ids", Key: "id", Values: map[string]MemberValue{"contract_ids": id, "numbers": number, "y": id}}, "no column"},
		{"no identifiers", Members{Key: "id", Values: map[string]MemberValue{"contract_ids": id, "numbers": number}}, "need a list"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := Module{Name: "x", SQL: table, Tables: []Table{{
				Name: "x", Key: []string{"id"}, Columns: columns, Members: &test.members,
			}}}.Validate()
			if test.want == "" && err != nil || test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Errorf("Validate() = %v, want an error about %q", err, test.want)
			}
		})
	}
}
