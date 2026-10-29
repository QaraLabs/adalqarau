package snapshot

import (
	"context"
	"fmt"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/ingest"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// Copying in batches is only a way to bound memory: a build frozen in many
// small batches holds exactly what one frozen in a single batch holds.
func TestBatchesDoNotChangeWhatIsFrozen(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := chtest.Open(t)
	store := ingest.NewStore(db)

	day := time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)
	var older, newer []*argusv1.ContractSnapshot
	var tendersBefore, tendersAfter []*argusv1.TenderSnapshot
	for id := int64(1); id <= 30; id++ {
		snapshot := func(updated time.Time, sum float64) *argusv1.ContractSnapshot {
			return &argusv1.ContractSnapshot{
				Contract: &argusv1.Contract{
					Id: id, RootId: id, LastUpdateDate: timestamppb.New(updated), ContractSum: sum,
					FinYear: 2025, CustomerBin: "100000000001", SupplierBin: fmt.Sprint(200000000000 + id),
				},
				Plans: []*argusv1.ContractPlan{
					{Id: 10 * id, Amount: sum / 2},
					// The source repeats a planned item; its last copy wins.
					{Id: 10 * id, Amount: sum / 4},
					{Id: 10*id + 1, Amount: sum / 4},
				},
				Acts: []*argusv1.Act{{Id: 10 * id, TypeAct: 1}},
				Payments: []*argusv1.Payment{
					{Id: 10 * id, PaySum: sum / 10, PayDate: timestamppb.New(updated)},
					{PaySum: sum / 20, PayDate: timestamppb.New(updated.Add(time.Hour))},
				},
			}
		}
		older = append(older, snapshot(day, float64(1000*id)))
		newer = append(newer, snapshot(day.Add(24*time.Hour), float64(2000*id)))

		participants := []*argusv1.TenderParticipant{{Id: id, SupplierBin: fmt.Sprint(300000000000 + id)}}
		tendersBefore = append(tendersBefore, &argusv1.TenderSnapshot{TrdBuyId: 500 + id, Participants: participants})
		if id%3 == 0 {
			// The latest snapshot of this tender has no participants.
			participants = nil
		} else {
			participants = append(participants, &argusv1.TenderParticipant{Id: 100 + id, SupplierBin: "300000000999"})
		}
		tendersAfter = append(tendersAfter, &argusv1.TenderSnapshot{TrdBuyId: 500 + id, Participants: participants})
	}
	// The newer snapshots arrive first: the current state follows the source
	// modification time, not the order of arrival.
	for _, contracts := range [][]*argusv1.ContractSnapshot{newer, older} {
		if err := store.Contracts(ctx, contracts); err != nil {
			t.Fatalf("ingest contracts: %v", err)
		}
	}
	for _, tenders := range [][]*argusv1.TenderSnapshot{tendersBefore, tendersAfter} {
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
