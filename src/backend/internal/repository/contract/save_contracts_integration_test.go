package contract

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/QaraLabs/adalqarau/src/backend/internal/db"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	contractmodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// saveErr keeps only the error of Save for tests that assert on stored rows.
func saveErr(_ []contractmodel.Contract, err error) error {
	return err
}

func TestSaveSnapshotFreshnessPostgres(t *testing.T) {
	pool := newContractSnapshotDatabase(t)
	repository := NewRepository(db.New(pool), pool, func(tx pgx.Tx) Queries { return db.New(tx) })
	newer := snapshotFixture(1, "2026-09-05T10:00:00+05:00", 200)
	save := func(c contractmodel.Contract) {
		t.Helper()
		require.NoError(t, saveErr(repository.Save(t.Context(), []contractmodel.Contract{c}, 1)))
	}
	save(newer)
	before := snapshotState(t, pool, 1)
	for _, sourceTime := range []string{"2026-09-04T10:00:00+05:00", "", "invalid"} {
		stale := snapshotFixture(1, sourceTime, 100)
		save(stale)
		assert.JSONEq(t, before, snapshotState(t, pool, 1), sourceTime)
		stale.Deleted = 1
		save(stale)
		assert.JSONEq(t, before, snapshotState(t, pool, 1), "stale tombstone")
	}
	var xminBefore, xminAfter string
	require.NoError(t, pool.QueryRow(t.Context(), `SELECT xmin::text FROM contracts WHERE id = 1`).Scan(&xminBefore))
	save(newer)
	require.NoError(t, pool.QueryRow(t.Context(), `SELECT xmin::text FROM contracts WHERE id = 1`).Scan(&xminAfter))
	assert.Equal(t, xminBefore, xminAfter, "identical parent must avoid a physical update")

	// Equivalent instants, including portal-local timestamps, still refresh nested evidence.
	equal := snapshotFixture(1, "2026-09-05 10:00:00", 300)
	equal.ContractSum = newer.ContractSum
	save(equal)
	require.NoError(t, pool.QueryRow(t.Context(), `SELECT xmin::text FROM contracts WHERE id = 1`).Scan(&xminAfter))
	assert.Equal(t, xminBefore, xminAfter)
	assertSnapshotEvidence(t, pool, 1, 200, 300)

	unknown := snapshotFixture(2, "", 100)
	save(unknown)
	unknown = snapshotFixture(2, "invalid", 150)
	save(unknown)
	assertSnapshotEvidence(t, pool, 2, 150, 150)
	unknown.LastUpdateDate = newer.LastUpdateDate
	unknown.ContractSum = 200
	save(unknown)
	assertSnapshotEvidence(t, pool, 2, 200, 150)

	// Deduplication selects a complete newest snapshot even across batch boundaries.
	oldest := snapshotFixture(3, "", 100)
	latest := snapshotFixture(3, newer.LastUpdateDate, 200)
	equalLatest := snapshotFixture(3, "2026-09-05T05:00:00Z", 300)
	require.NoError(t, saveErr(repository.Save(t.Context(), []contractmodel.Contract{latest, oldest, equalLatest, oldest}, 1)))
	assertSnapshotEvidence(t, pool, 3, 300, 300)

	beforeMixed := snapshotState(t, pool, 1)
	require.NoError(t, saveErr(repository.Save(t.Context(), []contractmodel.Contract{
		snapshotFixture(1, "2026-09-01", 100), snapshotFixture(4, newer.LastUpdateDate, 400),
	}, 10)))
	assert.JSONEq(t, beforeMixed, snapshotState(t, pool, 1))
	assertSnapshotEvidence(t, pool, 4, 400, 400)

	newer.Deleted = 1
	newer.LastUpdateDate = "2026-09-06T10:00:00+05:00"
	save(newer)
	deleted := snapshotState(t, pool, 1)
	save(equal)
	assert.JSONEq(t, deleted, snapshotState(t, pool, 1), "older active snapshot cannot resurrect a tombstone")
	var children int
	require.NoError(t, pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM acts WHERE contract_id=1) + (SELECT count(*) FROM contract_payments WHERE contract_id=1) + (SELECT count(*) FROM contract_plans WHERE contract_id=1)`).Scan(&children))
	assert.Zero(t, children)
}

func TestSaveConcurrentSnapshotFreshnessPostgres(t *testing.T) {
	pool := newContractSnapshotDatabase(t)
	for index, scenario := range []struct{ newerFirst, existing bool }{{true, false}, {false, false}, {true, true}, {false, true}} {
		t.Run(fmt.Sprintf("newer_first_%t_existing_%t", scenario.newerFirst, scenario.existing), func(t *testing.T) {
			id := int64(index + 1)
			newer := snapshotFixture(id, "2026-09-05T10:00:00+05:00", 200)
			older := snapshotFixture(id, "2026-09-04T10:00:00+05:00", 100)
			first, second := older, newer
			if scenario.newerFirst {
				first, second = newer, older
			}
			if scenario.existing {
				initial := snapshotFixture(id, first.LastUpdateDate, 50)
				initial.ContractSum = first.ContractSum
				repository := NewRepository(db.New(pool), pool, func(tx pgx.Tx) Queries { return db.New(tx) })
				require.NoError(t, saveErr(repository.Save(t.Context(), []contractmodel.Contract{initial}, 1)))
			}
			locked, release := make(chan struct{}), make(chan struct{})
			firstRepo := NewRepository(db.New(pool), pool, func(tx pgx.Tx) Queries {
				return &pausedSnapshotQueries{Queries: db.New(tx), locked: locked, release: release}
			})
			secondRepo := NewRepository(db.New(pool), pool, func(tx pgx.Tx) Queries { return db.New(tx) })
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			errs := make(chan error, 2)
			go func() { errs <- saveErr(firstRepo.Save(ctx, []contractmodel.Contract{first}, 1)) }()
			select {
			case <-locked:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			go func() { errs <- saveErr(secondRepo.Save(ctx, []contractmodel.Contract{second}, 1)) }()
			blocked := assert.Eventually(t, func() bool {
				var waiting bool
				err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT FROM pg_stat_activity WHERE datname=current_database() AND cardinality(pg_blocking_pids(pid)) > 0)`).Scan(&waiting)
				return err == nil && waiting
			}, 5*time.Second, 10*time.Millisecond, "second snapshot must wait for the uncommitted parent row")
			close(release)
			require.NoError(t, <-errs)
			require.NoError(t, <-errs)
			require.True(t, blocked)
			assertSnapshotEvidence(t, pool, id, 200, 200)
		})
	}
}

type pausedSnapshotQueries struct {
	Queries
	locked  chan struct{}
	release chan struct{}
}

func (q *pausedSnapshotQueries) UpsertContractsFromJSON(ctx context.Context, payload string) error {
	if err := q.Queries.UpsertContractsFromJSON(ctx, payload); err != nil {
		return err
	}
	close(q.locked)
	select {
	case <-q.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func snapshotFixture(id int64, sourceTime string, value float64) contractmodel.Contract {
	return contractmodel.Contract{
		ID: id, LastUpdateDate: sourceTime, ContractSum: value,
		Customer:         company.Company{PID: id * 10, NameRu: fmt.Sprint(value)},
		Supplier:         company.Company{PID: id*10 + 1, NameRu: fmt.Sprint(value)},
		Acts:             []contractmodel.Act{{ID: id * 100, NumberAct: fmt.Sprint(value)}},
		ContractPayments: []contractmodel.Payment{{ID: id * 100, PayDate: "2026-09-01", PaySum: value}},
		ContractUnits:    []contractmodel.Unit{{Plans: &contractmodel.Plan{ID: id * 100, Price: value}}},
	}
}

func assertSnapshotEvidence(t *testing.T, pool *pgxpool.Pool, id int64, parentValue, childValue float64) {
	t.Helper()
	var sum, payment, price float64
	var act, customer, supplier string
	require.NoError(t, pool.QueryRow(t.Context(), `SELECT c.contract_sum, a.number_act, p.pay_sum, cp.price, customer.name_ru, supplier.name_ru
 FROM contracts c JOIN acts a ON a.contract_id=c.id JOIN contract_payments p ON p.contract_id=c.id
 JOIN contract_plans cp ON cp.contract_id=c.id JOIN company customer ON customer.pid=c.id*10
 JOIN company supplier ON supplier.pid=c.id*10+1 WHERE c.id=$1`, id).Scan(&sum, &act, &payment, &price, &customer, &supplier))
	assert.Equal(t, parentValue, sum)
	assert.Equal(t, childValue, payment)
	assert.Equal(t, childValue, price)
	assert.Equal(t, fmt.Sprint(childValue), act)
	assert.Equal(t, fmt.Sprint(childValue), customer)
	assert.Equal(t, fmt.Sprint(childValue), supplier)
}

func snapshotState(t *testing.T, pool *pgxpool.Pool, id int64) string {
	t.Helper()
	var state string
	require.NoError(t, pool.QueryRow(t.Context(), `SELECT jsonb_build_object(
 'contract', (SELECT to_jsonb(c) FROM contracts c WHERE id=$1),
 'acts', (SELECT jsonb_agg(a ORDER BY id) FROM acts a WHERE contract_id=$1),
 'payments', (SELECT jsonb_agg(p ORDER BY id) FROM contract_payments p WHERE contract_id=$1),
 'plans', (SELECT jsonb_agg(p ORDER BY id) FROM contract_plans p WHERE contract_id=$1),
 'companies', (SELECT jsonb_agg(c ORDER BY pid) FROM company c WHERE pid IN ($1*10, $1*10+1)))::text`, id).Scan(&state))
	return state
}

func newContractSnapshotDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("CONTRACT_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("CONTRACT_TEST_DATABASE_URL is not set")
	}
	admin, err := pgxpool.New(t.Context(), databaseURL)
	require.NoError(t, err)
	name := fmt.Sprintf("contract_snapshot_test_%d", time.Now().UnixNano())
	_, err = admin.Exec(t.Context(), "CREATE DATABASE "+pgx.Identifier{name}.Sanitize())
	require.NoError(t, err)
	config, err := pgxpool.ParseConfig(databaseURL)
	require.NoError(t, err)
	config.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	require.NoError(t, err)
	t.Cleanup(func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
		admin.Close()
	})
	schema, err := os.ReadFile("../../../sqlc/schema.sql")
	require.NoError(t, err)
	_, err = pool.Exec(t.Context(), string(schema))
	require.NoError(t, err)
	return pool
}
