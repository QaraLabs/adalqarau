package analytics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/rnu"
	suspiciouscontracts "github.com/QaraLabs/adalqarau/src/backend/internal/model/suspicious_contracts"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

func flagCell(value bool) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Flag{Flag: value}}
}

func instantCell(at time.Time) *analyticsv1.Cell {
	return &analyticsv1.Cell{Kind: &analyticsv1.Cell_Time{Time: timestamppb.New(at)}}
}

func TestCompaniesAreReadBeyondOnePage(t *testing.T) {
	t.Parallel()
	fake := &tableFake{responses: []*analyticsv1.QueryResponse{
		{Columns: []string{"bin", "name_ru", "customer"}, Rows: []*analyticsv1.Row{row(textCell("A"), textCell("Альфа"), flagCell(true))}},
		{Columns: []string{"bin", "name_ru", "customer"}, Rows: []*analyticsv1.Row{row(textCell("B"), textCell("Бета"), flagCell(false))}},
	}}
	reads := newTableClient(t, fake).FactReads()

	bins := make([]string, maxPageSize+1)
	bins[0], bins[maxPageSize] = "A", "B"
	companies, err := reads.ListByBINs(t.Context(), bins)

	require.NoError(t, err)
	require.Len(t, fake.queries, 2)
	assert.Equal(t, "companies", fake.queries[0].GetTable())
	assert.True(t, fake.queries[0].GetScope().GetAllRegions(), "names are shown whatever the caller's regions")
	require.Len(t, companies, 2)
	assert.Equal(t, "Альфа", companies["A"].NameRu)
	assert.Equal(t, 1, companies["A"].Customer)
	assert.Equal(t, 0, companies["B"].Customer)
}

func TestACompanyNobodyNamedIsNil(t *testing.T) {
	t.Parallel()
	reads := newTableClient(t, &tableFake{}).FactReads()

	card, err := reads.GetByBIN(t.Context(), "missing")

	require.NoError(t, err)
	assert.Nil(t, card)
}

func TestJointBidderContractsReadTheSharedTendersInTheCallersRegions(t *testing.T) {
	t.Parallel()
	fake := &tableFake{responses: []*analyticsv1.QueryResponse{
		{Columns: []string{"trd_buy_id", "companies"}, Rows: []*analyticsv1.Row{row(integerCell(11), integerCell(2)), row(integerCell(12), integerCell(2))}},
		{Columns: []string{"id", "fakt_trade_name", "crdate"}, Total: 2, Rows: []*analyticsv1.Row{
			row(integerCell(5), textCell("Конкурс"), instantCell(time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC))),
		}},
	}}
	reads := newTableClient(t, fake).FactReads()
	month := int32(3)

	contracts, total, err := reads.GetJointBidderContracts(t.Context(), []string{" A ", "B", "A", ""}, 2025, &month, []int32{7}, 1, 0)

	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	require.Len(t, contracts, 1)
	assert.Equal(t, "2025-03-01 06:00:00+00", contracts[0].CrDate)

	groups := fake.aggregates[0]
	assert.Len(t, groups.GetWhere()[0].GetAnyOf()[0].GetValues(), 2, "blank and repeated BINs do not count")
	assert.Equal(t, int64(2), groups.GetHaving()[0].GetAnyOf()[0].GetValues()[0].GetInteger())

	read := fake.queries[0]
	assert.Equal(t, []int32{7}, read.GetScope().GetAllowed().GetRegionIds())
	assert.Len(t, read.GetWhere(), 3, "tenders, year, and month")
	assert.Equal(t, analyticsv1.Operator_OPERATOR_MONTH_IN, read.GetWhere()[2].GetAnyOf()[0].GetOp())
}

func TestJointBidderContractsWithoutASharedTenderReadNoContracts(t *testing.T) {
	t.Parallel()
	fake := &tableFake{}
	reads := newTableClient(t, fake).FactReads()

	contracts, total, err := reads.GetJointBidderContracts(t.Context(), []string{"A", "B"}, 0, nil, nil, 10, 0)

	require.NoError(t, err)
	assert.Empty(t, contracts)
	assert.Zero(t, total)
	assert.Empty(t, fake.queries)
}

func TestContractPaymentsResumeInsideACursorContract(t *testing.T) {
	t.Parallel()
	payDate := time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC)
	fake := &tableFake{responses: []*analyticsv1.QueryResponse{
		{Columns: []string{"id"}, Rows: []*analyticsv1.Row{row(integerCell(5)), row(integerCell(6))}},
		{Columns: []string{"contract_id", "ordinal", "pay_date", "pay_sum"}, Rows: []*analyticsv1.Row{
			row(integerCell(5), integerCell(3), instantCell(payDate), numberCell(10)),
			row(integerCell(6), integerCell(0), instantCell(payDate), numberCell(20)),
		}},
	}}
	reads := newTableClient(t, fake).FactReads()

	payments, err := reads.ListContractPayments(t.Context(),
		export.GetIndicatorFilter{Regions: region.Regions{region.Astana}, Years: []int32{2025}, TradeMethods: []string{"Конкурс"}},
		5, 2, 100)

	require.NoError(t, err)
	require.Len(t, payments, 2)
	assert.Equal(t, "2025-03-01 06:00:00+00", payments[0].PayDate)
	assert.Equal(t, int64(3), payments[0].Ordinal, "the next batch resumes after this position")

	contractsRead := fake.queries[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, contractsRead.GetWhere()[0].GetAnyOf()[0].GetOp(), "the cursor's contract may have payments left")
	assert.Len(t, contractsRead.GetWhere(), 3)
	assert.NotNil(t, contractsRead.GetScope().GetAllowed())

	paymentsRead := fake.queries[1]
	assert.True(t, paymentsRead.GetScope().GetAllRegions())
	require.Len(t, paymentsRead.GetWhere(), 2)
	resume := paymentsRead.GetWhere()[1].GetAnyOf()
	require.Len(t, resume, 2)
	assert.Equal(t, "contract_id", resume[0].GetColumn())
	assert.Equal(t, "ordinal", resume[1].GetColumn(), "a date cannot resume: payments of a contract may share one")
	assert.Equal(t, int64(2), resume[1].GetValues()[0].GetInteger())
}

func TestExportContractClausesSelectEveryRequestedYearAndTradeMethod(t *testing.T) {
	t.Parallel()

	require.Len(t, exportContractClauses(export.GetIndicatorFilter{}, 0, false), 1)

	where := exportContractClauses(export.GetIndicatorFilter{
		Years: []int32{2024, 2025}, TradeMethods: []string{"Конкурс", "Аукцион"},
	}, 0, false)

	require.Len(t, where, 3)
	year := where[1].GetAnyOf()[0]
	assert.Equal(t, "fin_year", year.GetColumn())
	require.Len(t, year.GetValues(), 2)
	assert.Equal(t, int64(2024), year.GetValues()[0].GetInteger())
	assert.Equal(t, int64(2025), year.GetValues()[1].GetInteger())
	tradeMethod := where[2].GetAnyOf()[0]
	assert.Equal(t, "fakt_trade_name", tradeMethod.GetColumn())
	require.Len(t, tradeMethod.GetValues(), 2)
	assert.Equal(t, "Конкурс", tradeMethod.GetValues()[0].GetText())
	assert.Equal(t, "Аукцион", tradeMethod.GetValues()[1].GetText())
}

func TestExportContractClausesApplyMonthsAndBINSearch(t *testing.T) {
	t.Parallel()

	where := exportContractClauses(export.GetIndicatorFilter{
		Months: []int32{3}, SearchText: export.SortOption{CustomerBIN: "1000", Supplier: "2000"},
	}, 0, false)

	require.Len(t, where, 4)
	assert.Equal(t, "crdate", where[1].GetAnyOf()[0].GetColumn())
	assert.Equal(t, "customer_bin", where[2].GetAnyOf()[0].GetColumn())
	assert.Equal(t, "supplier_bin", where[3].GetAnyOf()[0].GetColumn())

	named := exportContractClauses(export.GetIndicatorFilter{SearchText: export.SortOption{Customer: "ТОО Ромашка"}}, 0, false)
	assert.Len(t, named, 1, "contracts store no names, so a name selects nothing here")
}

func TestContractPaymentsMoveToTheNextPageOfContracts(t *testing.T) {
	t.Parallel()
	contractPage := make([]*analyticsv1.Row, maxPageSize)
	for i := range contractPage {
		contractPage[i] = row(integerCell(int64(i + 1)))
	}
	fake := &tableFake{responses: []*analyticsv1.QueryResponse{
		{Columns: []string{"id"}, Rows: contractPage},
		{}, // no payments on that page
		{Columns: []string{"id"}, Rows: []*analyticsv1.Row{row(integerCell(2000))}},
		{Columns: []string{"contract_id", "pay_sum"}, Rows: []*analyticsv1.Row{row(integerCell(2000), numberCell(1))}},
	}}
	reads := newTableClient(t, fake).FactReads()

	payments, err := reads.ListContractPayments(t.Context(), export.GetIndicatorFilter{}, 0, 0, 10)

	require.NoError(t, err)
	require.Len(t, payments, 1)
	assert.Equal(t, int64(2000), payments[0].ContractID)
	assert.Equal(t, int64(maxPageSize), fake.queries[2].GetWhere()[0].GetAnyOf()[0].GetValues()[0].GetInteger())
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER, fake.queries[2].GetWhere()[0].GetAnyOf()[0].GetOp())
}

func TestExecutionDetailsFollowTheChainInScope(t *testing.T) {
	t.Parallel()
	signed := time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC)
	fake := &tableFake{
		responses: []*analyticsv1.QueryResponse{
			{Columns: []string{"id", "root_id", "fakt_sum", "sign_date"}, Rows: []*analyticsv1.Row{
				row(integerCell(2), integerCell(1), numberCell(50), instantCell(signed)),
			}},
			{Columns: []string{"id", "root_id", "sign_date"}, Rows: []*analyticsv1.Row{
				row(integerCell(2), integerCell(1), instantCell(signed)),
				row(integerCell(1), integerCell(0), instantCell(signed.Add(-time.Hour))),
				row(integerCell(3), integerCell(1), &analyticsv1.Cell{}),
				// Its identifier is the root, but it belongs to another chain.
				row(integerCell(1), integerCell(9), instantCell(signed)),
			}},
		},
		byKey: map[string]*analyticsv1.QueryResponse{
			contractPaymentsTable: {Columns: []string{"id", "contract_id", "pay_date", "pay_sum"}, Rows: []*analyticsv1.Row{
				row(integerCell(7), integerCell(1), instantCell(signed.Add(time.Hour)), numberCell(10)),
			}},
			contractActsTable: {Columns: []string{"id", "contract_id", "approve_date", "number_act"}, Rows: []*analyticsv1.Row{
				row(integerCell(8), integerCell(1), instantCell(signed), textCell("A-1")),
				row(integerCell(9), integerCell(1), &analyticsv1.Cell{}, textCell("A-2")),
			}},
		},
	}
	reads := newTableClient(t, fake).FactReads()

	details, err := reads.GetExecutionDetails(t.Context(), 2, []int64{7})

	require.NoError(t, err)
	assert.Equal(t, "2025-03-01T06:00:00+00:00", details.SignedAt)
	require.Len(t, details.Amendments, 3)
	assert.Equal(t, []int64{3, 1, 2}, []int64{details.Amendments[0].ContractID, details.Amendments[1].ContractID, details.Amendments[2].ContractID})
	require.Len(t, details.Events, 3)
	assert.Equal(t, "A-1", details.Events[0].Number)
	assert.Equal(t, "payment", details.Events[1].Type)
	assert.Equal(t, "A-2", details.Events[2].Number, "an event without a date comes last")
	assert.Equal(t, []int32{7}, fake.queries[1].GetScope().GetAllowed().GetRegionIds())
	byTable := make(map[string]*analyticsv1.QueryRequest, len(fake.queries))
	for _, q := range fake.queries[2:] {
		byTable[q.GetTable()] = q
	}
	assert.True(t, byTable[contractPaymentsTable].GetScope().GetAllRegions())
	assert.Len(t, byTable[contractActsTable].GetWhere(), 2, "deleted acts are left out")
}

func TestExecutionDetailsCheckTheScopeOnTheBuildTheEvidenceComesFrom(t *testing.T) {
	t.Parallel()
	signed := time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC)
	contract := []*analyticsv1.Row{row(integerCell(1), integerCell(0), instantCell(signed))}
	fake := &tableFake{
		// A build is published while the reads are under way.
		publishes: []string{"before", "after"},
		responses: []*analyticsv1.QueryResponse{
			{Columns: []string{"id", "root_id", "sign_date"}, Rows: contract},
			{Columns: []string{"id", "root_id", "sign_date"}, Rows: contract},
			{Columns: []string{"id", "contract_id", "pay_date"}, Rows: []*analyticsv1.Row{row(integerCell(7), integerCell(1), instantCell(signed))}},
			{Columns: []string{"id", "contract_id", "approve_date"}, Rows: []*analyticsv1.Row{row(integerCell(8), integerCell(1), instantCell(signed))}},
		},
	}
	reads := newTableClient(t, fake).FactReads()

	_, err := reads.GetExecutionDetails(t.Context(), 1, []int64{7})

	require.NoError(t, err)
	assert.Equal(t, 1, fake.pins)
	require.Len(t, fake.queries, 4)
	for _, query := range fake.queries {
		assert.Equal(t, "before", query.GetBuildId(), "read of %s", query.GetTable())
	}
	assert.True(t, fake.queries[2].GetScope().GetAllRegions(), "the evidence is read across regions")
}

func TestChildReadsKeepTheBuildAnExportPinned(t *testing.T) {
	t.Parallel()
	fake := &tableFake{publishes: []string{"export", "later"}}
	pinned, err := newTableClient(t, fake).Pinned(t.Context())
	require.NoError(t, err)

	_, err = pinned.FactReads().ListContractPayments(t.Context(), export.GetIndicatorFilter{}, 0, 0, 10)

	require.NoError(t, err)
	assert.Equal(t, 1, fake.pins, "a pinned client is not pinned again")
	require.Len(t, fake.queries, 1)
	assert.Equal(t, "export", fake.queries[0].GetBuildId())
}

func TestJointBidderContractsReadOneBuild(t *testing.T) {
	t.Parallel()
	fake := &tableFake{
		publishes: []string{"before", "after"},
		responses: []*analyticsv1.QueryResponse{
			{Columns: []string{"trd_buy_id"}, Rows: []*analyticsv1.Row{row(integerCell(11))}},
			{Columns: []string{"id"}},
		},
	}
	reads := newTableClient(t, fake).FactReads()

	_, _, err := reads.GetJointBidderContracts(t.Context(), []string{"A", "B"}, 0, nil, []int32{7}, 10, 0)

	require.NoError(t, err)
	require.Len(t, fake.aggregates, 1)
	require.Len(t, fake.queries, 1)
	assert.Equal(t, "before", fake.aggregates[0].GetBuildId())
	assert.Equal(t, "before", fake.queries[0].GetBuildId())
}

func TestChildReadsFailWithNothingPublished(t *testing.T) {
	t.Parallel()
	fake := &tableFake{publishes: []string{""}}
	reads := newTableClient(t, fake).FactReads()

	_, err := reads.GetExecutionDetails(t.Context(), 1, nil)

	require.ErrorIs(t, err, apperror.ErrAnalyticsNotBuilt)
	assert.Empty(t, fake.queries)
}

func TestExecutionDetailsOfAContractOutOfScopeAreNotFound(t *testing.T) {
	t.Parallel()
	reads := newTableClient(t, &tableFake{}).FactReads()

	_, err := reads.GetExecutionDetails(t.Context(), 2, []int64{7})

	require.ErrorIs(t, err, suspiciouscontracts.ErrContractNotFound)
}

func TestContractStatesReadEveryIdentifier(t *testing.T) {
	t.Parallel()
	updated := time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC)
	fake := &tableFake{responses: []*analyticsv1.QueryResponse{{
		Columns: []string{"id", "last_update_date", "deleted"},
		Rows:    []*analyticsv1.Row{row(integerCell(1), instantCell(updated), flagCell(true))},
	}}}
	reads := newTableClient(t, fake).FactReads()

	states, err := reads.ContractStates(t.Context(), []int64{1, 2})

	require.NoError(t, err)
	require.Len(t, states, 1)
	assert.True(t, states[1].Deleted)
	assert.True(t, states[1].LastUpdateDate.Equal(updated))
}

func TestRNUIsReadInTheCallersScopeWithOpenEntriesFirst(t *testing.T) {
	t.Parallel()
	ended := time.Date(2025, 3, 1, 6, 0, 0, 0, time.UTC)
	fake := &tableFake{responses: []*analyticsv1.QueryResponse{{
		Columns: []string{"source_entry_id", "rnu_id", "end_date"},
		Rows: []*analyticsv1.Row{
			row(textCell("older"), integerCell(1), instantCell(ended.AddDate(-1, 0, 0))),
			row(textCell("newer"), integerCell(1), instantCell(ended)),
			row(textCell("open"), integerCell(1), &analyticsv1.Cell{}),
		},
	}}}
	reads := newTableClient(t, fake).RegisterReads()

	entries, err := reads.ListCompany(t.Context(), "S1", []int32{7}, false)

	require.NoError(t, err)
	require.Len(t, entries, 3)
	assert.Equal(t, []string{"open", "newer", "older"}, []string{entries[0].SourceEntryID, entries[1].SourceEntryID, entries[2].SourceEntryID})
	assert.Equal(t, []int32{7}, fake.queries[0].GetScope().GetAllowed().GetRegionIds())
}

func TestCompareRNUEntriesBreaksTiesByIdentifiers(t *testing.T) {
	t.Parallel()
	assert.Negative(t, compareRNUEntries(rnu.Entry{RNUID: 2}, rnu.Entry{RNUID: 1}))
	assert.Negative(t, compareRNUEntries(rnu.Entry{RNUID: 1, SourceEntryID: "b"}, rnu.Entry{RNUID: 1, SourceEntryID: "a"}))
	assert.Zero(t, compareRNUEntries(rnu.Entry{RNUID: 1}, rnu.Entry{RNUID: 1}))
}

func TestHistoryStartsAtTheBeginningOfAKazakhstanDay(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		now  time.Time
		days int32
		want time.Time
	}{
		{
			name: "the time of day does not move the first day",
			now:  time.Date(2025, 6, 10, 18, 0, 0, 0, time.UTC), // 23:00 in Almaty
			days: 3,
			want: time.Date(2025, 6, 6, 19, 0, 0, 0, time.UTC), // 7 June 00:00
		},
		{
			name: "the day is Kazakhstan's, not UTC's",
			now:  time.Date(2025, 6, 10, 19, 30, 0, 0, time.UTC), // 11 June 00:30
			days: 3,
			want: time.Date(2025, 6, 7, 19, 0, 0, 0, time.UTC), // 8 June 00:00
		},
		{
			name: "a day across the offset change starts at its own offset",
			now:  time.Date(2024, 3, 2, 12, 0, 0, 0, time.UTC),
			days: 3,
			want: time.Date(2024, 2, 27, 18, 0, 0, 0, time.UTC), // 28 Feb 00:00 at UTC+6
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			assert.True(t, firstHistoryDay(test.now, test.days).Equal(test.want), "got %s", firstHistoryDay(test.now, test.days).UTC())
		})
	}
}

func TestActiveTendersCarryTheAveragePriceOfTheirCodeAndUnit(t *testing.T) {
	t.Parallel()
	fake := &tableFake{responses: []*analyticsv1.QueryResponse{
		{Columns: []string{"id", "name_ru"}, Rows: []*analyticsv1.Row{row(integerCell(1), textCell("Закупка"))}},
		{Columns: []string{"tender_id", "id", "enstru_code", "unit_code"}, Rows: []*analyticsv1.Row{
			row(integerCell(1), integerCell(10), textCell("E1"), textCell("796")),
			row(integerCell(1), integerCell(11), textCell("E2"), textCell("796")),
			row(integerCell(1), integerCell(12), textCell(""), textCell("")),
		}},
		{Columns: []string{"ref_enstru_code", "ref_units_code", "prices", "priced_items"}, Rows: []*analyticsv1.Row{
			row(textCell("E1"), textCell("796"), numberCell(300), integerCell(2)),
		}},
	}}
	reads := newTableClient(t, fake).RegisterReads()

	tenders, err := reads.List(t.Context(), 0, 10, 365, []int32{7}, false)

	require.NoError(t, err)
	require.Len(t, tenders, 1)
	require.Len(t, tenders[0].Items, 3)
	require.NotNil(t, tenders[0].Items[0].HistoricalAveragePrice)
	assert.InDelta(t, 150.0, *tenders[0].Items[0].HistoricalAveragePrice, 0.001)
	assert.Nil(t, tenders[0].Items[1].HistoricalAveragePrice)
	assert.Nil(t, tenders[0].Items[2].HistoricalAveragePrice)

	average := fake.aggregates[0]
	assert.Equal(t, "plan_prices", average.GetTable())
	assert.Equal(t, []int32{7}, average.GetScope().GetAllowed().GetRegionIds())
	assert.Len(t, average.GetWhere()[0].GetAnyOf()[0].GetValues(), 2, "each code once, and no empty code")
	since := average.GetWhere()[2].GetAnyOf()[0]
	assert.Equal(t, analyticsv1.Operator_OPERATOR_GREATER_OR_EQUAL, since.GetOp())
	assert.Zero(t, since.GetValues()[0].GetTime().AsTime().In(calendarZone).Hour(), "the cutoff is the start of a day")
}
