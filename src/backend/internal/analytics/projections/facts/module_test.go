package facts_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/ingest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/projections/facts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/query"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

func table(t *testing.T, name string) module.Table {
	t.Helper()
	for _, declared := range facts.Module.Tables {
		if declared.Name == name {
			return declared
		}
	}
	t.Fatalf("table %s is not declared", name)
	return module.Table{}
}

func unixOf(t *testing.T, value any) int64 {
	t.Helper()
	instant, ok := value.(time.Time)
	require.True(t, ok, "not a time: %v", value)
	return instant.Unix()
}

func at(year int, month time.Month, day int) *timestamppb.Timestamp {
	return timestamppb.New(time.Date(year, month, day, 6, 0, 0, 0, time.UTC))
}

func contract(id, region int32, customer, supplier string, deleted bool, plans ...*analyticsv1.ContractPlan) *analyticsv1.ContractSnapshot {
	return &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: int64(id), RootId: int64(id), LastUpdateDate: at(2025, 3, 1), Crdate: at(2025, 3, 1),
			FinYear: 2025, RegionId: region, CustomerBin: customer, SupplierBin: supplier, Deleted: deleted,
		},
		Plans: plans,
	}
}

func build(t *testing.T, contracts []*analyticsv1.ContractSnapshot, prepare func(context.Context, *ingest.Store) error) *modtest.Built {
	t.Helper()
	return modtest.Run(t, modtest.Fixtures{Contracts: contracts, Prepare: prepare}, modtest.Step{Module: facts.Module, Params: map[string]float64{}})
}

func TestPlanPricesAddUpActiveItemsOfLiveContractsPerRegionAndDay(t *testing.T) {
	item := func(id int64, price float64, active, deleted bool) *analyticsv1.ContractPlan {
		return &analyticsv1.ContractPlan{
			Id: id, RefEnstruCode: "E1", RefUnitsCode: "796", Price: price,
			IsActive: active, IsDeleted: deleted, DateCreate: at(2025, 3, 2),
		}
	}
	built := build(t, []*analyticsv1.ContractSnapshot{
		contract(1, 7, "C", "S", false, item(1, 100, true, false), item(2, 300, true, false), item(3, 900, false, false), item(4, 900, true, true)),
		contract(2, 7, "C", "S", true, item(5, 900, true, false)),
		contract(3, 8, "C", "S", false, item(6, 50, true, false)),
	}, nil)

	rows := built.Rows(t, table(t, "plan_prices"))
	require.Len(t, rows, 2)
	assert.Equal(t, int64(7), rows[0]["region_id"])
	assert.InDelta(t, 400.0, rows[0]["price_sum"], 0.001)
	assert.Equal(t, int64(2), rows[0]["price_count"])
	assert.Equal(t, int64(8), rows[1]["region_id"])
	// The day is the Kazakhstan day of the item, as an instant.
	assert.EqualValues(t, time.Date(2025, 3, 1, 19, 0, 0, 0, time.UTC).Unix(), unixOf(t, rows[0]["created_on"]))
}

func TestPlanPricesOfTheFirstDayCountWholeAtItsKazakhstanStart(t *testing.T) {
	// 10 June 00:30 in Almaty is still 9 June in UTC. The item belongs to
	// 10 June, and a history starting that day includes it.
	early := timestamppb.New(time.Date(2025, 6, 9, 19, 30, 0, 0, time.UTC))
	late := timestamppb.New(time.Date(2025, 6, 9, 18, 59, 0, 0, time.UTC)) // 9 June 23:59
	item := func(id int64, created *timestamppb.Timestamp) *analyticsv1.ContractPlan {
		return &analyticsv1.ContractPlan{
			Id: id, RefEnstruCode: "E1", RefUnitsCode: "796", Price: 100, IsActive: true, DateCreate: created,
		}
	}
	built := build(t, []*analyticsv1.ContractSnapshot{contract(1, 7, "C", "S", false, item(1, early), item(2, late))}, nil)

	firstDay := time.Date(2025, 6, 9, 19, 0, 0, 0, time.UTC) // 10 June 00:00 in Almaty
	result, err := query.NewReader(built.DB).Query(context.Background(), built.BuildID, table(t, "plan_prices"), query.Request{
		Scope: query.Scope{AllRegions: true},
		Where: []query.Clause{{{Column: "created_on", Op: query.GreaterOrEqual, Values: []any{firstDay}}}},
		Limit: 10,
	})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1, "the item of the first day counts, the one before it does not")
	assert.Equal(t, firstDay.Unix(), unixOf(t, result.Rows[0][2]))
}

func TestEnstruCodesTakeTheUnitOfTheEarliestItem(t *testing.T) {
	built := build(t, []*analyticsv1.ContractSnapshot{contract(1, 7, "C", "S", false,
		&analyticsv1.ContractPlan{Id: 20, RefEnstruCode: "E1", RefUnitsCode: "166"},
		&analyticsv1.ContractPlan{Id: 10, RefEnstruCode: "E1", RefUnitsCode: "796"},
		&analyticsv1.ContractPlan{Id: 30, RefEnstruCode: "E2"},
	)}, nil)

	rows := built.Rows(t, table(t, "enstru_codes"))
	require.Len(t, rows, 1)
	assert.Equal(t, "E1", rows[0]["ref_enstru_code"])
	assert.Equal(t, "796", rows[0]["ref_units_code"])
}

func TestRNUIsTheLatestCompleteGeneration(t *testing.T) {
	entry := func(id, bin string) *analyticsv1.RNUEntry {
		return &analyticsv1.RNUEntry{SourceEntryId: id, RnuId: 1, SupplierBin: bin, StartDate: at(2025, 1, 1)}
	}
	built := build(t, []*analyticsv1.ContractSnapshot{
		contract(1, 7, "S1", "X", false),
		contract(2, 8, "X", "S1", false),
		contract(3, 9, "X", "S1", true),
	}, func(ctx context.Context, store *ingest.Store) error {
		// Generation 1 is replaced by 2 and its removed entry goes; generation
		// 3 never completed, so its entry never appears.
		if err := store.RNUEntries(ctx, &analyticsv1.Generation{Id: 1, Complete: true}, []*analyticsv1.RNUEntry{entry("gone", "S2")}); err != nil {
			return err
		}
		if err := store.RNUEntries(ctx, &analyticsv1.Generation{Id: 2}, []*analyticsv1.RNUEntry{entry("kept", "S1")}); err != nil {
			return err
		}
		if err := store.RNUEntries(ctx, &analyticsv1.Generation{Id: 2, Complete: true}, []*analyticsv1.RNUEntry{entry("other", "S3")}); err != nil {
			return err
		}
		return store.RNUEntries(ctx, &analyticsv1.Generation{Id: 3}, []*analyticsv1.RNUEntry{entry("partial", "S4")})
	})

	rows := built.Rows(t, table(t, "rnu_entries"))
	require.Len(t, rows, 2)
	assert.Equal(t, "kept", rows[0]["source_entry_id"])
	// Regions of the company's live contracts, on either side of them.
	assert.ElementsMatch(t, []int64{7, 8}, rows[0]["regions"])
	assert.Equal(t, "other", rows[1]["source_entry_id"])
	// A company without contracts belongs to no region.
	assert.Empty(t, rows[1]["regions"])
}

func TestRNUWithoutAGenerationIsEmpty(t *testing.T) {
	built := build(t, nil, nil)
	assert.Empty(t, built.Rows(t, table(t, "rnu_entries")))
	assert.Empty(t, built.Rows(t, table(t, "active_tenders")))
}

func TestActiveTendersFollowTheWindowOfLaterGenerations(t *testing.T) {
	tender := func(id int64, name string, published *timestamppb.Timestamp) *analyticsv1.ActiveTender {
		return &analyticsv1.ActiveTender{
			Id: id, NameRu: name, CustomerRegionId: 7, PublishedAt: published, ApplicationDeadline: at(2030, 1, 1),
			Items: []*analyticsv1.ActiveTenderItem{{Id: id * 10, NameRu: name, Amount: 12.5}},
		}
	}
	built := build(t, nil, func(ctx context.Context, store *ingest.Store) error {
		first := []*analyticsv1.ActiveTender{
			tender(1, "old, before the later window", at(2024, 1, 1)),
			tender(2, "removed from the later window", at(2025, 6, 1)),
			tender(3, "stale name", at(2025, 6, 1)),
		}
		if err := store.ActiveTenders(ctx, &analyticsv1.Generation{Id: 1, Complete: true}, at(2023, 1, 1), first); err != nil {
			return err
		}
		second := []*analyticsv1.ActiveTender{tender(3, "current name", at(2025, 6, 1))}
		if err := store.ActiveTenders(ctx, &analyticsv1.Generation{Id: 2, Complete: true}, at(2025, 1, 1), second); err != nil {
			return err
		}
		// Never completed: it must not remove or change anything.
		return store.ActiveTenders(ctx, &analyticsv1.Generation{Id: 3}, at(2025, 1, 1), nil)
	})

	rows := built.Rows(t, table(t, "active_tenders"))
	require.Len(t, rows, 2)
	assert.Equal(t, int64(1), rows[0]["id"])
	assert.Equal(t, int64(3), rows[1]["id"])
	assert.Equal(t, "current name", rows[1]["name_ru"])

	items := built.Rows(t, table(t, "active_tender_items"))
	require.Len(t, items, 2)
	assert.Equal(t, int64(1), items[0]["tender_id"])
	assert.Equal(t, "current name", items[1]["name_ru"])
	assert.Equal(t, int64(7), items[1]["customer_region_id"])
	assert.InDelta(t, 12.5, items[1]["amount"], 0.001)
}

func TestRNURegionsRestrictACaller(t *testing.T) {
	built := build(t, []*analyticsv1.ContractSnapshot{contract(1, 7, "S1", "X", false)}, func(ctx context.Context, store *ingest.Store) error {
		return store.RNUEntries(ctx, &analyticsv1.Generation{Id: 1, Complete: true}, []*analyticsv1.RNUEntry{{SourceEntryId: "1", SupplierBin: "S1"}})
	})
	read := func(region int32) uint64 {
		result, err := query.NewReader(built.DB).Query(context.Background(), built.BuildID, table(t, "rnu_entries"), query.Request{
			Scope: query.Scope{Regions: []int32{region}}, WithTotal: true,
		})
		require.NoError(t, err)
		return result.Total
	}
	assert.Equal(t, uint64(1), read(7))
	assert.Equal(t, uint64(0), read(8))
}

func TestJointTendersAreFoundByCountingDistinctCompanies(t *testing.T) {
	built := build(t, nil, func(ctx context.Context, store *ingest.Store) error {
		participants := func(bins ...string) []*analyticsv1.TenderParticipant {
			rows := make([]*analyticsv1.TenderParticipant, 0, len(bins))
			for i, bin := range bins {
				rows = append(rows, &analyticsv1.TenderParticipant{Id: int64(i + 1), SupplierBin: bin})
			}
			return rows
		}
		return store.TenderParticipants(ctx, []*analyticsv1.TenderSnapshot{
			{TrdBuyId: 1, Participants: participants("A", "B", "C")},
			{TrdBuyId: 2, Participants: participants("A", "A")},
		})
	})
	result, err := query.NewReader(built.DB).Aggregate(context.Background(), built.BuildID, table(t, "tender_participants"), query.AggregateRequest{
		Scope:    query.Scope{AllRegions: true},
		Where:    []query.Clause{{{Column: "supplier_bin", Op: query.In, Values: []any{"A", "B"}}}},
		GroupBy:  []string{"trd_buy_id"},
		Measures: []query.Measure{{Name: "companies", Function: query.CountDistinct, Columns: []string{"supplier_bin"}}},
		Having:   []query.Clause{{{Column: "companies", Op: query.In, Values: []any{int64(2)}}}},
		Limit:    10,
	})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, int64(1), result.Rows[0][0])
}

func TestEveryDeclaredFactTableIsReadable(t *testing.T) {
	built := build(t, []*analyticsv1.ContractSnapshot{{
		Contract: contract(1, 7, "C", "S", false).Contract,
		Acts:     []*analyticsv1.Act{{Id: 1, SumFine: 5}},
		Payments: []*analyticsv1.Payment{{Id: 1, PaySum: 10, PayDate: at(2025, 3, 3)}},
		Customer: &analyticsv1.Company{Bin: "C", Pid: 1, NameRu: "Заказчик", Customer: true, Year: 2025},
	}}, func(ctx context.Context, store *ingest.Store) error {
		if err := store.ReferencePrices(ctx, []*analyticsv1.ReferencePrice{{RefEnstruCode: "E", RefUnitsCode: "796", Year: 2024}}); err != nil {
			return err
		}
		return store.TenderParticipants(ctx, []*analyticsv1.TenderSnapshot{{
			TrdBuyId: 1, Participants: []*analyticsv1.TenderParticipant{{Id: 1, SupplierBin: "S"}},
		}})
	})
	for _, declared := range facts.Module.Tables {
		built.Rows(t, declared)
	}
	assert.Len(t, built.Rows(t, table(t, "contracts")), 1)
	assert.Len(t, built.Rows(t, table(t, "contract_acts")), 1)
	assert.Len(t, built.Rows(t, table(t, "contract_payments")), 1)
	assert.Len(t, built.Rows(t, table(t, "reference_prices")), 1)
	assert.Len(t, built.Rows(t, table(t, "tender_participants")), 1)
	companies := built.Rows(t, table(t, "companies"))
	require.Len(t, companies, 1)
	assert.Equal(t, true, companies[0]["customer"])
}
