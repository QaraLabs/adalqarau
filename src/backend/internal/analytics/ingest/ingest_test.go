package ingest_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chdb"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/chtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/ingest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// fill sets every scalar and timestamp field of a message to a value derived
// from the field's number and seed, so that two fields never hold the same
// value and a value stored in the wrong column is detected.
func fill(message proto.Message, seed int) {
	reflected := message.ProtoReflect()
	fields := reflected.Descriptor().Fields()
	for i := range fields.Len() {
		field := fields.Get(i)
		if field.IsList() || field.IsMap() {
			continue
		}
		n := seed*100 + int(field.Number())
		switch field.Kind() {
		case protoreflect.Int64Kind:
			reflected.Set(field, protoreflect.ValueOfInt64(int64(n)))
		case protoreflect.Int32Kind:
			reflected.Set(field, protoreflect.ValueOfInt32(int32(n)))
		case protoreflect.DoubleKind:
			reflected.Set(field, protoreflect.ValueOfFloat64(float64(n)+0.25))
		case protoreflect.StringKind:
			reflected.Set(field, protoreflect.ValueOfString(fmt.Sprintf("%s-%d", field.Name(), seed)))
		case protoreflect.BoolKind:
			reflected.Set(field, protoreflect.ValueOfBool(true))
		case protoreflect.MessageKind:
			if field.Message().FullName() == "google.protobuf.Timestamp" {
				at := time.Date(2024, 1, 1, 0, 0, n, 0, time.UTC)
				reflected.Set(field, protoreflect.ValueOfMessage(timestamppb.New(at).ProtoReflect()))
			}
		}
	}
}

// assertRowMatches compares every field of a message with the column of the
// same name in the single row a query returns.
func assertRowMatches(t *testing.T, db *chdb.DB, message proto.Message, query string, args ...any) {
	t.Helper()
	rows, err := db.Query(context.Background(), query, args...)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	if !rows.Next() {
		t.Fatalf("no row for %q %v", query, args)
	}

	columns := rows.Columns()
	values := make([]any, len(columns))
	for i, columnType := range rows.ColumnTypes() {
		values[i] = reflect.New(columnType.ScanType()).Interface()
	}
	if err = rows.Scan(values...); err != nil {
		t.Fatalf("scan: %v", err)
	}
	stored := make(map[string]any, len(columns))
	for i, column := range columns {
		stored[column] = reflect.ValueOf(values[i]).Elem().Interface()
	}

	reflected := message.ProtoReflect()
	fields := reflected.Descriptor().Fields()
	for i := range fields.Len() {
		field := fields.Get(i)
		if field.IsList() {
			continue
		}
		name := string(field.Name())
		got, present := stored[name]
		if !present {
			t.Errorf("%s: field %s has no column", reflected.Descriptor().Name(), name)
			continue
		}
		want := reflected.Get(field)
		if !sameValue(field, want, got) {
			t.Errorf("%s.%s: stored %v (%T), sent %v", reflected.Descriptor().Name(), name, got, got, want)
		}
	}
}

func sameValue(field protoreflect.FieldDescriptor, want protoreflect.Value, got any) bool {
	switch field.Kind() {
	case protoreflect.MessageKind:
		timestamp, isTimestamp := want.Message().Interface().(*timestamppb.Timestamp)
		if !isTimestamp {
			return false
		}
		sent := timestamp.AsTime()
		switch stored := got.(type) {
		case time.Time:
			return stored.Equal(sent)
		case *time.Time:
			return stored != nil && stored.Equal(sent)
		}
		return false
	case protoreflect.Int64Kind, protoreflect.Int32Kind:
		stored := reflect.ValueOf(got)
		if stored.CanInt() {
			return stored.Int() == want.Int()
		}
		return stored.CanUint() && int64(stored.Uint()) == want.Int()
	case protoreflect.DoubleKind:
		// Money columns are exact decimals; the rest are floats.
		if amount, isMoney := got.(decimal.Decimal); isMoney {
			return amount.Equal(decimal.NewFromFloat(want.Float()))
		}
		return got == want.Float()
	case protoreflect.StringKind:
		return got == want.String()
	case protoreflect.BoolKind:
		return got == want.Bool()
	}
	return false
}

func TestLandingRowsMatchSnapshots(t *testing.T) {
	t.Parallel()
	db := chtest.Open(t)
	store := ingest.NewStore(db)
	ctx := context.Background()

	snapshot := &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{},
		Plans:    []*analyticsv1.ContractPlan{{}},
		Acts:     []*analyticsv1.Act{{}},
		Payments: []*analyticsv1.Payment{{}},
		Customer: &analyticsv1.Company{},
		Supplier: &analyticsv1.Company{},
	}
	fill(snapshot.GetContract(), 1)
	fill(snapshot.GetPlans()[0], 2)
	fill(snapshot.GetActs()[0], 3)
	fill(snapshot.GetPayments()[0], 4)
	fill(snapshot.GetCustomer(), 5)
	fill(snapshot.GetSupplier(), 6)
	if err := store.Contracts(ctx, []*analyticsv1.ContractSnapshot{snapshot}); err != nil {
		t.Fatalf("ingest contracts: %v", err)
	}

	contractID := snapshot.GetContract().GetId()
	assertRowMatches(t, db, snapshot.GetContract(), "SELECT * FROM contract_snapshots WHERE id = ?", contractID)
	assertRowMatches(t, db, snapshot.GetPlans()[0], "SELECT * FROM contract_plan_snapshots WHERE contract_id = ?", contractID)
	assertRowMatches(t, db, snapshot.GetActs()[0], "SELECT * FROM contract_act_snapshots WHERE contract_id = ?", contractID)
	assertRowMatches(t, db, snapshot.GetPayments()[0], "SELECT * FROM contract_payment_snapshots WHERE contract_id = ?", contractID)
	assertRowMatches(t, db, snapshot.GetCustomer(), "SELECT * FROM companies WHERE bin = ?", snapshot.GetCustomer().GetBin())
	assertRowMatches(t, db, snapshot.GetSupplier(), "SELECT * FROM companies WHERE bin = ?", snapshot.GetSupplier().GetBin())

	tender := &analyticsv1.TenderSnapshot{TrdBuyId: 77, Participants: []*analyticsv1.TenderParticipant{{}}}
	fill(tender.GetParticipants()[0], 7)
	if err := store.TenderParticipants(ctx, []*analyticsv1.TenderSnapshot{tender}); err != nil {
		t.Fatalf("ingest tender participants: %v", err)
	}
	assertRowMatches(t, db, tender.GetParticipants()[0], "SELECT * FROM tender_participant_snapshots WHERE trd_buy_id = 77")

	price := &analyticsv1.ReferencePrice{}
	fill(price, 8)
	if err := store.ReferencePrices(ctx, []*analyticsv1.ReferencePrice{price}); err != nil {
		t.Fatalf("ingest reference prices: %v", err)
	}
	assertRowMatches(t, db, price, "SELECT * FROM reference_price_snapshots WHERE ref_enstru_code = ?", price.GetRefEnstruCode())
}

func TestIdenticalSnapshotIsStoredOnce(t *testing.T) {
	t.Parallel()
	db := chtest.Open(t)
	store := ingest.NewStore(db)
	ctx := context.Background()

	snapshot := &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{Id: 10, ContractSum: 100},
		Plans:    []*analyticsv1.ContractPlan{{Id: 1, Amount: 60}, {Id: 2, Amount: 40}},
	}
	for range 3 {
		if err := store.Contracts(ctx, []*analyticsv1.ContractSnapshot{snapshot}); err != nil {
			t.Fatalf("ingest contracts: %v", err)
		}
	}

	// FINAL applies the merge the engine performs in the background, so the
	// counts below are what storage converges to.
	var contracts, plans uint64
	if err := db.QueryRow(ctx, "SELECT count() FROM contract_snapshots FINAL").Scan(&contracts); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "SELECT count() FROM contract_plan_snapshots FINAL").Scan(&plans); err != nil {
		t.Fatal(err)
	}
	if contracts != 1 || plans != 2 {
		t.Fatalf("stored %d contracts and %d plans, want 1 and 2", contracts, plans)
	}
}

func TestIdenticalReferencePriceIsStoredOnce(t *testing.T) {
	t.Parallel()
	db := chtest.Open(t)
	store := ingest.NewStore(db)
	ctx := context.Background()

	price := func(median float64) []*analyticsv1.ReferencePrice {
		return []*analyticsv1.ReferencePrice{{
			RefEnstruCode: "code", RefUnitsCode: "796", Year: 2025, RecordCount: 3, MedianPrice: median,
		}}
	}
	// A changed value is a new snapshot of the same price.
	for _, median := range []float64{1234.565, 1234.565, 1234.565, 1300} {
		if err := store.ReferencePrices(ctx, price(median)); err != nil {
			t.Fatalf("ingest reference prices: %v", err)
		}
	}

	var stored uint64
	var medians []decimal.Decimal
	if err := db.QueryRow(ctx, "SELECT count(), arraySort(groupArray(median_price)) FROM reference_price_snapshots FINAL").
		Scan(&stored, &medians); err != nil {
		t.Fatal(err)
	}
	if stored != 2 {
		t.Fatalf("stored %d snapshots, want 2", stored)
	}
	// A median between two tiyn amounts keeps its half tiyn.
	if !medians[0].Equal(decimal.RequireFromString("1234.565")) {
		t.Fatalf("stored median %s, want 1234.565", medians[0])
	}
}

func TestInvalidRequestsAreRejected(t *testing.T) {
	t.Parallel()
	db := chtest.Open(t)
	store := ingest.NewStore(db)
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
	}{
		{"contract without id", func() error {
			return store.Contracts(ctx, []*analyticsv1.ContractSnapshot{{Contract: &analyticsv1.Contract{}}})
		}},
		{"snapshot without contract", func() error {
			return store.Contracts(ctx, []*analyticsv1.ContractSnapshot{{}})
		}},
		{"too many contracts", func() error {
			return store.Contracts(ctx, make([]*analyticsv1.ContractSnapshot, ingest.MaxSnapshotsPerCall+1))
		}},
		{"amount beyond the money range", func() error {
			return store.Contracts(ctx, []*analyticsv1.ContractSnapshot{{
				Contract: &analyticsv1.Contract{Id: 1, ContractSum: 1e17},
			}})
		}},
		{"amount that is not a number", func() error {
			return store.Contracts(ctx, []*analyticsv1.ContractSnapshot{{
				Contract: &analyticsv1.Contract{Id: 1},
				Plans:    []*analyticsv1.ContractPlan{{Id: 1, Amount: math.NaN()}},
			}})
		}},
		{"tender without id", func() error {
			return store.TenderParticipants(ctx, []*analyticsv1.TenderSnapshot{{}})
		}},
		{"reference price without a catalogue code", func() error {
			return store.ReferencePrices(ctx, []*analyticsv1.ReferencePrice{{RefUnitsCode: "796", Year: 2025}})
		}},
		{"reference price without a unit", func() error {
			return store.ReferencePrices(ctx, []*analyticsv1.ReferencePrice{{RefEnstruCode: "code", Year: 2025}})
		}},
		{"reference price without a year", func() error {
			return store.ReferencePrices(ctx, []*analyticsv1.ReferencePrice{{RefEnstruCode: "code", RefUnitsCode: "796"}})
		}},
		{"reference price with a negative median", func() error {
			return store.ReferencePrices(ctx, []*analyticsv1.ReferencePrice{{
				RefEnstruCode: "code", RefUnitsCode: "796", Year: 2025, MedianPrice: -1,
			}})
		}},
		{"reference price with a median that is not a number", func() error {
			return store.ReferencePrices(ctx, []*analyticsv1.ReferencePrice{{
				RefEnstruCode: "code", RefUnitsCode: "796", Year: 2025, MedianPrice: math.NaN(),
			}})
		}},
		{"too many reference prices", func() error {
			return store.ReferencePrices(ctx, make([]*analyticsv1.ReferencePrice, ingest.MaxSnapshotsPerCall+1))
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if err := test.call(); !errors.Is(err, ingest.ErrInvalid) {
				t.Fatalf("got %v, want ErrInvalid", err)
			}
		})
	}
}
