package snapshot

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/ingest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// Copying in batches is only a way to bound memory: a build frozen in many
// small batches holds exactly what one frozen in a single batch holds.
func TestBatchesDoNotChangeWhatIsFrozen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := chtest.Open(t)
	store := ingest.NewStore(db)

	day := time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)
	var older, newer []*analyticsv1.ContractSnapshot
	var tendersBefore, tendersAfter []*analyticsv1.TenderSnapshot
	for id := int64(1); id <= 30; id++ {
		snapshot := func(updated time.Time, sum float64) *analyticsv1.ContractSnapshot {
			return &analyticsv1.ContractSnapshot{
				Contract: &analyticsv1.Contract{
					Id: id, RootId: id, LastUpdateDate: timestamppb.New(updated), ContractSum: sum,
					FinYear: 2025, CustomerBin: "100000000001", SupplierBin: fmt.Sprint(200000000000 + id),
				},
				Plans: []*analyticsv1.ContractPlan{
					{Id: 10 * id, Amount: sum / 2},
					// The source repeats a planned item; its last copy wins.
					{Id: 10 * id, Amount: sum / 4},
					{Id: 10*id + 1, Amount: sum / 4},
				},
				Acts: []*analyticsv1.Act{{Id: 10 * id, TypeAct: 1}},
				Payments: []*analyticsv1.Payment{
					{Id: 10 * id, PaySum: sum / 10, PayDate: timestamppb.New(updated)},
					{PaySum: sum / 20, PayDate: timestamppb.New(updated.Add(time.Hour))},
				},
			}
		}
		older = append(older, snapshot(day, float64(1000*id)))
		newer = append(newer, snapshot(day.Add(24*time.Hour), float64(2000*id)))

		participants := []*analyticsv1.TenderParticipant{{Id: id, SupplierBin: fmt.Sprint(300000000000 + id)}}
		tendersBefore = append(tendersBefore, &analyticsv1.TenderSnapshot{TrdBuyId: 500 + id, Participants: participants})
		if id%3 == 0 {
			// The latest snapshot of this tender has no participants.
			participants = nil
		} else {
			participants = append(participants, &analyticsv1.TenderParticipant{Id: 100 + id, SupplierBin: "300000000999"})
		}
		tendersAfter = append(tendersAfter, &analyticsv1.TenderSnapshot{TrdBuyId: 500 + id, Participants: participants})
	}
	// The newer snapshots arrive first: the current state follows the source
	// modification time, not the order of arrival.
	for _, contracts := range [][]*analyticsv1.ContractSnapshot{newer, older} {
		if err := store.Contracts(ctx, contracts); err != nil {
			t.Fatalf("ingest contracts: %v", err)
		}
	}
	for _, tenders := range [][]*analyticsv1.TenderSnapshot{tendersBefore, tendersAfter} {
		if err := store.TenderParticipants(ctx, tenders); err != nil {
			t.Fatalf("ingest tenders: %v", err)
		}
	}

	ranges, err := db.KeyRanges(ctx, db.Base()+".contract_snapshots", "id", 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranges) < 4 {
		t.Fatalf("30 contracts in batches of 4 were cut into %d ranges", len(ranges))
	}

	checksums := make(map[string]string)
	for _, build := range []struct {
		id    string
		batch uint64
	}{{"whole", 1_000_000}, {"batched", 4}} {
		if err = db.Exec(ctx, db.Render("CREATE DATABASE ${build}", build.id)); err != nil {
			t.Fatalf("create build database: %v", err)
		}
		frozen, runErr := run(ctx, db, build.id, build.batch)
		if runErr != nil {
			t.Fatalf("snapshot in batches of %d: %v", build.batch, runErr)
		}
		if frozen != 30 {
			t.Fatalf("batches of %d froze %d contracts, want 30", build.batch, frozen)
		}
		for _, table := range []string{"contracts", "contract_plans", "contract_acts", "contract_payments", "tender_participants"} {
			var rows, sum uint64
			query := db.Render(fmt.Sprintf("SELECT count(), sum(cityHash64(*)) FROM ${build}.%s", table), build.id)
			if err = db.QueryRow(ctx, query).Scan(&rows, &sum); err != nil {
				t.Fatalf("checksum %s: %v", table, err)
			}
			checksum := fmt.Sprintf("%d rows, sum %d", rows, sum)
			if want, seen := checksums[table]; seen && checksum != want {
				t.Errorf("%s: batches of %d hold %s, one batch holds %s", table, build.batch, checksum, want)
			}
			checksums[table] = checksum
		}
	}

	var sum, plans, participants uint64
	row := db.QueryRow(ctx, db.Render("SELECT toUInt64(sum(contract_sum)), (SELECT count() FROM ${build}.contract_plans), "+
		"(SELECT count() FROM ${build}.tender_participants) FROM ${build}.contracts", "batched"))
	if err = row.Scan(&sum, &plans, &participants); err != nil {
		t.Fatal(err)
	}
	// The newer snapshot of every contract, two distinct planned items each,
	// and two participants for the 20 tenders whose latest list is not empty.
	if sum != 2000*465 || plans != 60 || participants != 40 {
		t.Errorf("froze contract sum %d, %d planned items, %d participants; want %d, 60, 40", sum, plans, participants, 2000*465)
	}
}

func TestDeletedContractsHaveNoChildren(t *testing.T) {
	db := chtest.Open(t)
	ctx := context.Background()
	store := ingest.NewStore(db)

	day := time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC)
	snapshot := func(id int64, updated time.Time, deleted bool) *analyticsv1.ContractSnapshot {
		return &analyticsv1.ContractSnapshot{
			Contract: &analyticsv1.Contract{Id: id, RootId: id, LastUpdateDate: timestamppb.New(updated), FinYear: 2025, Deleted: deleted},
			Plans:    []*analyticsv1.ContractPlan{{Id: 10 * id, Amount: 1}},
			Acts:     []*analyticsv1.Act{{Id: 10 * id, TypeAct: 1}},
			Payments: []*analyticsv1.Payment{{Id: 10 * id, PaySum: 1, PayDate: timestamppb.New(updated)}},
		}
	}
	if err := store.Contracts(ctx, []*analyticsv1.ContractSnapshot{
		snapshot(1, day, false),
		// Deleted later: the source still sends its children.
		snapshot(2, day, false),
		snapshot(2, day.Add(time.Hour), true),
		// Restored later: its children count again.
		snapshot(3, day, true),
		snapshot(3, day.Add(time.Hour), false),
	}); err != nil {
		t.Fatalf("ingest contracts: %v", err)
	}

	if err := db.Exec(ctx, db.Render("CREATE DATABASE ${build}", "b")); err != nil {
		t.Fatalf("create build database: %v", err)
	}
	if _, err := Run(ctx, db, "b"); err != nil {
		t.Fatalf("snapshot: %v", err)
	}

	for _, table := range []string{"contract_plans", "contract_acts", "contract_payments"} {
		var contracts []int64
		rows, err := db.Query(ctx, db.Render("SELECT contract_id FROM ${build}."+table+" ORDER BY contract_id", "b"))
		if err != nil {
			t.Fatalf("read %s: %v", table, err)
		}
		for rows.Next() {
			var id int64
			if err = rows.Scan(&id); err != nil {
				t.Fatalf("scan %s: %v", table, err)
			}
			contracts = append(contracts, id)
		}
		rows.Close()
		if !slices.Equal(contracts, []int64{1, 3}) {
			t.Errorf("%s holds contracts %v, want [1 3]", table, contracts)
		}
	}
	var frozen uint64
	if err := db.QueryRow(ctx, db.Render("SELECT count() FROM ${build}.contracts", "b")).Scan(&frozen); err != nil {
		t.Fatal(err)
	}
	if frozen != 3 {
		t.Errorf("froze %d contracts, want 3: a deleted contract keeps its row", frozen)
	}
	var landed uint64
	if err := db.QueryRow(ctx, "SELECT count() FROM "+db.Base()+".contract_plan_snapshots").Scan(&landed); err != nil {
		t.Fatal(err)
	}
	if landed != 5 {
		t.Errorf("landing table holds %d planned items, want 5: it is append-only", landed)
	}
}

// The source client reads a missing identifier of a planned item as 0. Such
// items are different purchases and are all kept; only an identified item the
// source repeats is taken once.
func TestPlannedItemsWithoutAnIdentifierAreAllKept(t *testing.T) {
	db := chtest.Open(t)
	ctx := context.Background()

	if err := ingest.NewStore(db).Contracts(ctx, []*analyticsv1.ContractSnapshot{{
		Contract: &analyticsv1.Contract{
			Id: 1, RootId: 1, FinYear: 2025,
			LastUpdateDate: timestamppb.New(time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC)),
		},
		Plans: []*analyticsv1.ContractPlan{
			{Amount: 1}, {Amount: 2}, {Amount: 2},
			{Id: 7, Amount: 10}, {Id: 7, Amount: 20},
		},
	}}); err != nil {
		t.Fatalf("ingest contracts: %v", err)
	}
	if err := db.Exec(ctx, db.Render("CREATE DATABASE ${build}", "b")); err != nil {
		t.Fatalf("create build database: %v", err)
	}
	if _, err := Run(ctx, db, "b"); err != nil {
		t.Fatalf("snapshot: %v", err)
	}

	var amounts []float64
	if err := db.QueryRow(ctx, db.Render(
		"SELECT arraySort(groupArray(toFloat64(amount))) FROM ${build}.contract_plans", "b")).Scan(&amounts); err != nil {
		t.Fatal(err)
	}
	if want := []float64{1, 2, 2, 20}; !slices.Equal(amounts, want) {
		t.Errorf("froze planned items of %v, want %v", amounts, want)
	}
}
