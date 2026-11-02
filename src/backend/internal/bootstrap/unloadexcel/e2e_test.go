package unloadexcel_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"

	s3adapter "github.com/QaraLabs/adalqarau/src/backend/internal/adapter/s3"
	"github.com/QaraLabs/adalqarau/src/backend/internal/exports"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/apperror"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/export"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
	shared "github.com/QaraLabs/adalqarau/src/backend/internal/pb/shared/v1"
	pb "github.com/QaraLabs/adalqarau/src/backend/internal/pb/unload_excel/v1"
)

const (
	contractsSheet = "Договоры_1"
	paymentsSheet  = "Оплаты_1"
	singleSheet    = "Sheet1_1"
)

var (
	onlyRegionA = region.Regions{region.Astana}
	everyone    = region.Regions(nil)
)

func fetchAll(filters *shared.CommonFilters) *pb.Request {
	return &pb.Request{IsFetchAll: true, CommonFilters: filters}
}

func page(number, limit int32) *pb.Request {
	return &pb.Request{Pagination: &shared.PaginationRequest{Page: number, Limit: limit}}
}

// indicatorExpectation is what one export must contain. Rows counts data rows.
type indicatorExpectation struct {
	name      string
	indicator pb.Indicator
	headers   []string
	rows      int
	// check looks at the rows, without their header.
	check func(*testing.T, [][]string)
}

func expectations(w *world) []indicatorExpectation {
	dumped, marginal := w.marks["dumped"][regionA], w.marks["marginal"][regionA]
	unit := w.marks["unit"][regionA]
	return []indicatorExpectation{
		{
			name: "contract sum increase", indicator: pb.Indicator_INDICATOR_CONTRACT_SUM_INCREASE,
			headers: []string{"ID", "Первый договор", "Ссылка первый", "Финальный договор"}, rows: 2,
			check: func(t *testing.T, rows [][]string) {
				amended := w.marks["amended"][regionA]
				row := rowWith(t, rows, 3, strconv.FormatInt(amended.ID, 10))
				assert.Equal(t, strconv.FormatInt(amended.RootID, 10), row[1])
				assert.Equal(t, "10000000.00", row[5])
				assert.Equal(t, "20000000.00", row[6])
				assert.Equal(t, "100.00", row[7])
				assert.Equal(t, amended.CustomerBIN, row[8])
			},
		},
		{
			name: "partnership intensity", indicator: pb.Indicator_INDICATOR_PARTNERSHIP_INTENSITY,
			headers: []string{"ID", "БИН Заказчика", "БИН Исполнителя", "Количество общих сделок"}, rows: 2,
			check: func(t *testing.T, rows [][]string) {
				pair := w.marks["pair"][regionA]
				row := rowWith(t, rows, 1, pair.CustomerBIN)
				assert.Equal(t, pair.SupplierBIN, row[2])
				assert.Equal(t, "5", row[3])
			},
		},
		{
			name: "accelerated payments", indicator: pb.Indicator_INDICATOR_ACCELERATED_PAYMENTS,
			headers: []string{"ID", "Номер договора", "Дата создания договора", "Дата оплаты договора"}, rows: 2,
			check: func(t *testing.T, rows [][]string) {
				early := w.marks["early"][regionA]
				row := rowWith(t, rows, 0, strconv.FormatInt(early.ID, 10))
				assert.Equal(t, early.ContractNumberSys, row[1])
				assert.Equal(t, "2025-03-04", row[3])
				assert.Equal(t, "1000", row[4])
			},
		},
		{
			name: "super dumping", indicator: pb.Indicator_INDICATOR_SUPER_DUMPING,
			headers: []string{"ID", "Ссылка", "Номер договора", "Процент демпинга %"}, rows: 200,
			check: func(t *testing.T, rows [][]string) {
				row := rowWith(t, rows, 0, strconv.FormatInt(dumped.ID, 10))
				assert.Equal(t, dumped.ContractNumberSys, row[2], "the table has no number; the workbook still shows it")
				assert.Equal(t, "50.00", row[3])
				assert.Equal(t, "20000000", row[4])
				assert.Equal(t, region.Astana.String(), row[9])
				assert.True(t, strings.HasPrefix(row[11], "2025-03-03"), "creation date, not the zero time: %q", row[11])
			},
		},
		{
			name: "minimal dumping", indicator: pb.Indicator_INDICATOR_MINIMAL_DUMPING,
			headers: []string{"ID", "Ссылка", "Номер договора", "Процент демпинга %"}, rows: 2,
			check: func(t *testing.T, rows [][]string) {
				row := rowWith(t, rows, 0, strconv.FormatInt(marginal.ID, 10))
				assert.Equal(t, marginal.ContractNumberSys, row[2])
				assert.Equal(t, "1.96", row[3])
				assert.True(t, strings.HasPrefix(row[11], "2025-03-03"), "creation date, not the zero time: %q", row[11])
			},
		},
		{
			name: "joint bidders", indicator: pb.Indicator_INDICATOR_JOINT_BIDDERS,
			headers: []string{"ID", "БИН Участника 1", "БИН Участника 2", "Количество совместных тендеров"}, rows: 2,
			check: func(t *testing.T, rows [][]string) {
				won := w.marks["bidders"][regionA]
				row := rowWith(t, rows, 1, won.SupplierBIN)
				assert.Equal(t, "3", row[3])
				assert.Equal(t, region.Astana.String(), row[9])
			},
		},
		{
			name: "anomalous prices", indicator: pb.Indicator_INDICATOR_ANOMALOUS_PRICES,
			headers: []string{"ID", "ID Договора", "Ссылка", "Код ТРУ"}, rows: 200,
			check: func(t *testing.T, rows [][]string) {
				priced := w.marks["priced"][regionA]
				row := rowWith(t, rows, 1, strconv.FormatInt(priced.ID, 10))
				assert.Equal(t, "priced01", row[3])
				assert.Equal(t, "Товар", row[4])
				assert.Equal(t, "2000000", row[6])
				assert.Equal(t, "200000.00", row[9])
			},
		},
		{
			name: "contract fragmentation", indicator: pb.Indicator_INDICATOR_CONTRACT_FRAGMENTATION,
			headers: []string{"ID", "БИН Заказчика", "Наименование заказчика", "БИН Исполнителя"}, rows: 2,
			check: func(t *testing.T, rows [][]string) {
				part := w.marks["fragment"][regionA]
				row := rowWith(t, rows, 1, part.CustomerBIN)
				assert.Equal(t, part.Customer.NameRu, row[2])
				assert.Equal(t, "fragment01", row[5])
				assert.Equal(t, "2", row[12])
				assert.Equal(t, "1000000", row[13])
			},
		},
		{
			name: "suspicious contracts", indicator: pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS,
			headers: []string{"Номер договора", "ID договора", "БИН заказчика", "БИН поставщика"}, rows: 2 + bulkReviewRows,
			check: func(t *testing.T, rows [][]string) {
				review := w.marks["review"][regionA]
				row := rowWith(t, rows, 1, strconv.FormatInt(review.ID, 10))
				assert.Equal(t, review.ContractNumberSys, row[0])
				assert.Equal(t, "190", row[5])
			},
		},
		{
			name: "seasonal year-end spike", indicator: pb.Indicator_INDICATOR_SEASONAL_YEAR_END_SPIKE,
			headers: []string{"ID", "БИН заказчика", "Наименование заказчика", "БИН поставщика"}, rows: 2,
			check: func(t *testing.T, rows [][]string) {
				december := w.marks["december"][regionA]
				row := rowWith(t, rows, 1, december.CustomerBIN)
				assert.Equal(t, "2025", row[5])
				assert.Equal(t, "1", row[9])
			},
		},
		{
			name: "duplicate plan costs", indicator: pb.Indicator_INDICATOR_DUPLICATE_PLAN_COSTS,
			headers: []string{"ID", "БИН заказчика", "Наименование заказчика", "БИН поставщика"}, rows: 2,
			check: func(t *testing.T, rows [][]string) {
				doubled := w.marks["doubled"][regionA]
				row := rowWith(t, rows, 1, doubled.CustomerBIN)
				assert.Equal(t, "double01", row[7])
				assert.Equal(t, "Дубль", row[8], "a name, not a pointer")
				assert.Equal(t, "200", row[10])
			},
		},
		{
			name: "unit quantity anomalies", indicator: pb.Indicator_INDICATOR_UNIT_QUANTITY_ANOMALIES,
			headers: []string{"ID", "ID договора", "ID позиции", "БИН заказчика"}, rows: 1,
			check: func(t *testing.T, rows [][]string) {
				row := rowWith(t, rows, 1, strconv.FormatInt(unit.ID, 10))
				assert.Equal(t, "unitcode", row[9])
				assert.NotContains(t, row[10], "0x", "a name, not a pointer")
				assert.Equal(t, "1000000", row[13])
			},
		},
		roadmap("direct award concentration", pb.Indicator_INDICATOR_DIRECT_AWARD_CONCENTRATION, 2, w.marks["direct"][regionA]),
		roadmap("repeated need", pb.Indicator_INDICATOR_REPEATED_NEED, 2, w.marks["need"][regionA]),
		roadmap("multi-supplier fragmentation", pb.Indicator_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION, 6, w.marks["split"][regionA]),
		roadmap("payment without act", pb.Indicator_INDICATOR_PAYMENT_WITHOUT_ACT, 1, w.marks["unacted"][regionA]),
		roadmap("shared supplier contacts", pb.Indicator_INDICATOR_SHARED_SUPPLIER_CONTACTS, 12, w.marks["sharing"][regionA]),
		roadmap("anomalous prepayment", pb.Indicator_INDICATOR_ANOMALOUS_PREPAYMENT, 1, w.marks["prepaid"][regionA]),
	}
}

// roadmap expects a contract's evidence in a row of a roadmap indicator.
func roadmap(name string, indicator pb.Indicator, rows int, c *contract.Contract) indicatorExpectation {
	return indicatorExpectation{
		name: name, indicator: indicator,
		headers: []string{"ID", "Ключ доказательства", "Доказательство", "БИН заказчика", "БИН поставщика"}, rows: rows,
		check: func(t *testing.T, rows [][]string) {
			needle := strconv.FormatInt(c.ID, 10)
			if indicator == pb.Indicator_INDICATOR_SHARED_SUPPLIER_CONTACTS {
				needle = c.SupplierBIN
			}
			found := slices.ContainsFunc(rows, func(row []string) bool { return strings.Contains(row[2], needle) })
			assert.True(t, found, "no row has evidence of %s", needle)
			key := strings.TrimPrefix(strings.ToLower(indicator.String()), "indicator_") + ":"
			assert.True(t, strings.HasPrefix(rows[0][1], key), rows[0][1])
		},
	}
}

func rowWith(t *testing.T, rows [][]string, column int, value string) []string {
	t.Helper()
	index := slices.IndexFunc(rows, func(row []string) bool { return len(row) > column && row[column] == value })
	require.GreaterOrEqual(t, index, 0, "no row has %q in column %d", value, column)
	return rows[index]
}

func column(rows [][]string, index int) []string {
	values := make([]string, 0, len(rows))
	for _, row := range rows {
		values = append(values, row[index])
	}
	return values
}

func idsOf(contracts []*contract.Contract) []string {
	ids := make([]string, 0, len(contracts))
	for _, c := range contracts {
		ids = append(ids, strconv.FormatInt(c.ID, 10))
	}
	return ids
}

// requireExported runs one sweep and holds the export to having completed with
// its staging object gone.
func (r *e2eRig) requireExported(id int64) {
	r.t.Helper()
	r.process()
	row := r.row(id)
	require.Equal(r.t, export.UnloadStatusCompleted, row.Status, "attempts %d: %s", row.Attempts, row.LastError)
	require.NotEmpty(r.t, row.OutputKey)
	require.Empty(r.t, row.StagingKey)
	require.Empty(r.t, r.stagingObjects())
}

func TestExportEndToEnd(t *testing.T) {
	rig := newE2ERig(t)
	w := exportWorld()
	rig.ingest(w)
	rig.publishBuild("first")

	t.Run("every indicator", func(t *testing.T) {
		for _, expected := range expectations(w) {
			t.Run(expected.name, func(t *testing.T) {
				rig.t = t
				id := rig.requestUnload(everyone, expected.indicator, page(1, 200))
				rig.requireExported(id)
				file := rig.download(everyone, id)
				require.Equal(t, []string{singleSheet}, file.GetSheetList())
				rows := sheet(t, file, singleSheet)
				require.Equal(t, expected.headers, rows[0][:len(expected.headers)])
				require.Len(t, rows[1:], expected.rows)
				expected.check(t, rows[1:])
				assertIdentifiersAreText(t, file, rows)
			})
		}
	})

	t.Run("all indicators", func(t *testing.T) {
		rig.t = t
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
		rig.requireExported(id)
		file := rig.download(everyone, id)
		require.Equal(t, []string{
			"Индикатор №1_1", "Индикатор №2_1", "Индикатор №3_1", "Индикатор №4_1", "Индикатор №5_1",
			contractsSheet, paymentsSheet,
		}, file.GetSheetList())

		assert.Len(t, sheet(t, file, "Индикатор №1_1")[1:], 2)
		assert.Len(t, sheet(t, file, "Индикатор №2_1")[1:], 2)
		assert.Len(t, sheet(t, file, "Индикатор №3_1")[1:], 2)
		assert.Len(t, sheet(t, file, "Индикатор №4_1")[1:], 2+bulkDumpedRows)
		assert.Len(t, sheet(t, file, "Индикатор №5_1")[1:], 2)

		contracts := sheet(t, file, contractsSheet)
		require.Equal(t, []string{"ID", "Номер договора", "Дата создания"}, contracts[0][:3])
		require.Len(t, contracts[1:], len(w.contracts), "every contract once")
		assert.ElementsMatch(t, idsOf(w.contracts), column(contracts[1:], 0))
		dumped := w.marks["dumped"][regionA]
		row := rowWith(t, contracts, 0, strconv.FormatInt(dumped.ID, 10))
		assert.Equal(t, dumped.ContractNumberSys, row[1])
		assert.Equal(t, "10000000", row[4])
		assert.Equal(t, dumped.CustomerBIN, row[9])
		assert.Equal(t, strconv.Itoa(int(regionA)), row[13])
		assert.Equal(t, methodAuction, row[14])

		payments := sheet(t, file, paymentsSheet)
		require.Equal(t, []string{"Contract ID", "Дата оплаты", "Сумма оплаты"}, payments[0])
		assert.Len(t, payments[1:], paymentsOf(w.contracts), "payments of one instant survive batch boundaries")
		assertNoDuplicatePayments(t, payments[1:])
	})

	t.Run("fetch all spans batches where a page does not", func(t *testing.T) {
		rig.t = t
		whole := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, fetchAll(nil))
		rig.requireExported(whole)
		rows := sheet(t, rig.download(everyone, whole), singleSheet)
		ids := column(rows[1:], 0)
		assert.Len(t, ids, 2+bulkDumpedRows)
		slices.Sort(ids)
		assert.Len(t, slices.Compact(ids), 2+bulkDumpedRows)

		past := rig.requestUnload(everyone, pb.Indicator_INDICATOR_PAYMENT_WITHOUT_ACT, page(2, 100))
		rig.requireExported(past)
		assert.Empty(t, sheet(t, rig.download(everyone, past), "Sheet1"), "a page past the end of a roadmap list is empty")

		for _, reader := range []struct {
			name      string
			indicator pb.Indicator
			total     int
			column    int
		}{
			{"anomalous prices", pb.Indicator_INDICATOR_ANOMALOUS_PRICES, 3 + bulkAnomalyRows, 0},
			{"suspicious contracts", pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS, 2 + bulkReviewRows, 1},
		} {
			id := rig.requestUnload(everyone, reader.indicator, fetchAll(nil))
			rig.requireExported(id)
			exported := sheet(t, rig.download(everyone, id), singleSheet)
			require.Len(t, exported[1:], reader.total, reader.name)
			unique := column(exported[1:], reader.column)
			slices.Sort(unique)
			assert.Len(t, slices.Compact(unique), reader.total, "%s: no row twice", reader.name)
		}

		// A page past one analytics page is what the request asked for, not
		// the first thousand rows and not a shifted window.
		first := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ANOMALOUS_PRICES, page(1, 1500))
		rig.requireExported(first)
		assert.Len(t, sheet(t, rig.download(everyone, first), singleSheet)[1:], 3+bulkAnomalyRows)
		second := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ANOMALOUS_PRICES, page(2, 1000))
		rig.requireExported(second)
		assert.Len(t, sheet(t, rig.download(everyone, second), singleSheet)[1:], 3+bulkAnomalyRows-1000)

		one := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUSPICIOUS_CONTRACTS, page(1, 1))
		rig.requireExported(one)
		assert.Len(t, sheet(t, rig.download(everyone, one), singleSheet)[1:], 1, "a page of suspicious contracts stays a page")
	})

	t.Run("region scope", func(t *testing.T) { testRegionScope(t, rig, w) })
	t.Run("filters", func(t *testing.T) { testFilters(t, rig, w) })
	t.Run("a new build does not mix", func(t *testing.T) { rig.t = t; testPinnedBuild(t, rig, w) })
}

// assertIdentifiersAreText holds an ID column to text: Excel keeps fifteen
// digits of a number and these identifiers have sixteen.
func assertIdentifiersAreText(t *testing.T, file *excelize.File, rows [][]string) {
	t.Helper()
	if len(rows) < 2 || rows[0][0] != "ID" {
		return
	}
	kind, err := file.GetCellType(singleSheet, "A2")
	require.NoError(t, err)
	assert.Equal(t, excelize.CellTypeInlineString, kind)
}

func assertNoDuplicatePayments(t *testing.T, rows [][]string) {
	t.Helper()
	// A contract's payments of one day differ by sum in every fixture.
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		key := strings.Join(row, "|")
		_, duplicate := seen[key]
		require.False(t, duplicate, "payment %s appears twice", key)
		seen[key] = struct{}{}
	}
}

func testRegionScope(t *testing.T, rig *e2eRig, w *world) {
	inRegionA := w.matching(func(c *contract.Contract) bool { return c.RegionID == regionA })

	t.Run("a limited user gets their rows only", func(t *testing.T) {
		rig.t = t
		id := rig.requestUnload(onlyRegionA, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
		rig.requireExported(id)
		file := rig.download(onlyRegionA, id)
		contracts := sheet(t, file, contractsSheet)
		assert.ElementsMatch(t, idsOf(inRegionA), column(contracts[1:], 0))
		for _, row := range contracts[1:] {
			require.Equal(t, strconv.Itoa(int(regionA)), row[13])
		}
		payments := sheet(t, file, paymentsSheet)
		assert.Len(t, payments[1:], paymentsOf(inRegionA))
		allowed := make(map[string]struct{}, len(inRegionA))
		for _, c := range inRegionA {
			allowed[strconv.FormatInt(c.ID, 10)] = struct{}{}
		}
		for _, row := range payments[1:] {
			require.Contains(t, allowed, row[0])
		}
		dumped := sheet(t, file, "Индикатор №4_1")
		assert.Len(t, dumped[1:], 1, "the bulk rows and the other region's row are out of scope")
		assert.Equal(t, strconv.FormatInt(w.marks["dumped"][regionA].ID, 10), dumped[1][0])
	})

	foreign := foreignBINs(w, inRegionA)
	for _, expected := range expectations(w) {
		t.Run("single "+expected.name, func(t *testing.T) {
			rig.t = t
			id := rig.requestUnload(onlyRegionA, expected.indicator, page(1, 100))
			rig.requireExported(id)
			file := rig.download(onlyRegionA, id)
			rows := sheet(t, file, file.GetSheetList()[0])
			for _, row := range rows {
				for _, cell := range row {
					require.NotContains(t, foreign, cell, "row of another region: %v", row)
				}
			}
		})
	}

	t.Run("a region the user has not is refused", func(t *testing.T) {
		rig.t = t
		_, err := rig.api.CreateUnload(rig.userContext(onlyRegionA), connect.NewRequest(&pb.CreateUnloadRequest{
			Author: "e2e-owner", Indicator: pb.Indicator_INDICATOR_ALL,
			Request: fetchAll(&shared.CommonFilters{Regions: []shared.Region{shared.Region(regionB)}}),
		}))
		require.ErrorContains(t, err, "region access denied")
	})

	t.Run("the download belongs to who asked", func(t *testing.T) {
		rig.t = t
		id := rig.requestUnload(onlyRegionA, pb.Indicator_INDICATOR_SUPER_DUMPING, page(1, 10))
		rig.requireExported(id)
		_, err := rig.api.DownloadUnload(rig.strangerContext(), connect.NewRequest(&pb.DownloadUnloadRequest{UnloadId: id}))
		require.ErrorContains(t, err, "unload not found")
	})
}

// foreignBINs are the BINs of contracts outside the given set and of nobody in it.
func foreignBINs(w *world, inside []*contract.Contract) map[string]struct{} {
	own := make(map[string]struct{}, len(inside)*2)
	for _, c := range inside {
		own[c.CustomerBIN], own[c.SupplierBIN] = struct{}{}, struct{}{}
	}
	foreign := map[string]struct{}{}
	for _, c := range w.contracts {
		for _, bin := range []string{c.CustomerBIN, c.SupplierBIN} {
			if _, mine := own[bin]; !mine {
				foreign[bin] = struct{}{}
			}
		}
	}
	return foreign
}

func testFilters(t *testing.T, rig *e2eRig, w *world) {
	allSheets := func(t *testing.T, filters *shared.CommonFilters) *excelize.File {
		rig.t = t
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(filters))
		rig.requireExported(id)
		return rig.download(everyone, id)
	}
	requireContracts := func(t *testing.T, file *excelize.File, want []*contract.Contract) {
		t.Helper()
		contracts := sheet(t, file, contractsSheet)
		assert.ElementsMatch(t, idsOf(want), column(contracts[1:], 0))
		// A workbook has no sheet for a list without rows.
		if want := paymentsOf(want); want > 0 || slices.Contains(file.GetSheetList(), paymentsSheet) {
			assert.Len(t, sheet(t, file, paymentsSheet)[1:], want)
		}
	}

	t.Run("several years", func(t *testing.T) {
		file := allSheets(t, &shared.CommonFilters{Years: []int32{fixtureYear - 1, fixtureYear}})
		requireContracts(t, file, w.contracts)
		older := allSheets(t, &shared.CommonFilters{Years: []int32{fixtureYear - 1}})
		requireContracts(t, older, w.matching(func(c *contract.Contract) bool { return c.FinYear == fixtureYear-1 }))
	})

	t.Run("several trade methods", func(t *testing.T) {
		methods := []string{methodAuction, methodContest}
		file := allSheets(t, &shared.CommonFilters{TradeMethods: methods})
		requireContracts(t, file, w.matching(func(c *contract.Contract) bool { return slices.Contains(methods, c.FaktTradeName) }))
	})

	t.Run("year, method and region together", func(t *testing.T) {
		file := allSheets(t, &shared.CommonFilters{
			Years: []int32{fixtureYear}, TradeMethods: []string{methodTender}, Regions: []shared.Region{shared.Region(regionB)},
		})
		requireContracts(t, file, w.matching(func(c *contract.Contract) bool {
			return c.FinYear == fixtureYear && c.FaktTradeName == methodTender && c.RegionID == regionB
		}))
	})

	t.Run("BIN search", func(t *testing.T) {
		dumped := w.marks["dumped"][regionA]
		file := allSheets(t, &shared.CommonFilters{Search: &shared.SearchFilter{CustomerBin: dumped.CustomerBIN}})
		requireContracts(t, file, []*contract.Contract{dumped})
		indicator := sheet(t, file, "Индикатор №4_1")
		require.Len(t, indicator[1:], 1)
		assert.Equal(t, dumped.CustomerBIN, indicator[1][7])

		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, &pb.Request{
			Pagination:    &shared.PaginationRequest{Page: 1, Limit: 100},
			CommonFilters: &shared.CommonFilters{Search: &shared.SearchFilter{Supplier: dumped.SupplierBIN}},
		})
		rig.requireExported(id)
		rows := sheet(t, rig.download(everyone, id), singleSheet)
		require.Len(t, rows[1:], 1)
		assert.Equal(t, dumped.SupplierBIN, rows[1][8])
	})

	t.Run("months", func(t *testing.T) {
		file := allSheets(t, &shared.CommonFilters{Months: []int32{6}})
		requireContracts(t, file, w.matching(func(c *contract.Contract) bool { return strings.Contains(c.CrDate, "-06-") }))
	})
}

// testPinnedBuild publishes a build while an export is paging: every sheet must
// still come from the build the export opened on.
func testPinnedBuild(t *testing.T, rig *e2eRig, w *world) {
	later := newWorld()
	later.next = 9_000_000
	added := later.add(later.bin(), later.bin(), regionA, methodAuction, plannedTenM, day(fixtureYear, time.July, 1))
	later.plan(added, contract.Plan{Amount: 2 * plannedTenM})
	later.pay(added, 500, day(fixtureYear, time.July, 2))
	rig.ingest(later)
	addedID := strconv.FormatInt(added.ID, 10)

	id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
	rig.analyticsLink.after(40, func() { rig.publishBuild("second") })
	rig.requireExported(id)
	rig.analyticsLink.restore()

	file := rig.download(everyone, id)
	contracts := sheet(t, file, contractsSheet)
	assert.Len(t, contracts[1:], len(w.contracts), "the build published midway adds no contract")
	assert.NotContains(t, column(contracts[1:], 0), addedID)
	assert.NotContains(t, column(sheet(t, file, "Индикатор №4_1")[1:], 0), addedID)
	assert.NotContains(t, column(sheet(t, file, paymentsSheet)[1:], 0), addedID)

	next := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
	rig.requireExported(next)
	file = rig.download(everyone, next)
	assert.Contains(t, column(sheet(t, file, contractsSheet)[1:], 0), addedID, "the next export sees it")
	assert.Contains(t, column(sheet(t, file, "Индикатор №4_1")[1:], 0), addedID)
}

func (r *e2eRig) stagingObjects() []string { return r.objectKeys(".staging") }

// finishRetries runs the remaining attempts of a row.
func (r *e2eRig) finishRetries(id int64) {
	r.t.Helper()
	for range 3 {
		if r.row(id).Status != export.UnloadStatusCreated {
			return
		}
		r.makeRetryDue(id)
		r.process()
	}
}

// requireFailed holds a row to having failed for good, with the reason on it.
func (r *e2eRig) requireFailed(id int64, wantError string) {
	r.t.Helper()
	row := r.row(id)
	require.Equal(r.t, export.UnloadStatusFailed, row.Status, "attempts %d: %s", row.Attempts, row.LastError)
	require.Equal(r.t, int32(3), row.Attempts)
	require.Contains(r.t, row.LastError, wantError)
	r.t.Logf("last_error: %s", row.LastError)
	require.Empty(r.t, row.OutputKey)
	spool, err := r.spoolContents()
	require.NoError(r.t, err)
	require.Empty(r.t, spool, "the spool is released")
}

func (r *e2eRig) notifiedOfFailure() int {
	failed := 0
	for _, message := range r.telegram.directMessages() {
		if message.chatID == e2eTelegramID && strings.Contains(message.text, "Ошибка при обработке выгрузки") {
			failed++
		}
	}
	return failed
}

func TestExportFailurePaths(t *testing.T) {
	rig := newE2ERig(t)
	w := exportWorld()
	rig.ingest(w)
	rig.publishBuild("first")

	t.Run("analytics down mid-export", func(t *testing.T) {
		rig.t = t
		notified := rig.notifiedOfFailure()
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
		rig.analyticsLink.after(30, rig.analyticsLink.cut)
		rig.process()
		first := rig.row(id)
		require.Equal(t, export.UnloadStatusCreated, first.Status, "the first failure is retried")
		require.Equal(t, int32(1), first.Attempts)
		require.Contains(t, first.LastError, "analytics")
		require.Equal(t, notified, rig.notifiedOfFailure(), "a retry is not a failure yet")
		require.Empty(t, first.StagingKey)
		require.Empty(t, rig.stagingObjects())

		rig.finishRetries(id)
		rig.requireFailed(id, "analytics")
		require.Empty(t, rig.stagingObjects())
		require.Equal(t, notified+1, rig.notifiedOfFailure(), "the owner hears once, at the end")
		rig.analyticsLink.restore()
	})

	t.Run("a retry after analytics returns has no duplicate rows", func(t *testing.T) {
		rig.t = t
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
		rig.analyticsLink.after(12, rig.analyticsLink.cut)
		rig.process()
		rig.analyticsLink.restore()
		failed := rig.row(id)
		require.Equal(t, export.UnloadStatusCreated, failed.Status, "cut late enough for rows to be written: %s", failed.LastError)
		rig.makeRetryDue(id)
		rig.requireExported(id)
		require.Equal(t, int32(2), rig.row(id).Attempts)

		file := rig.download(everyone, id)
		contracts := sheet(t, file, contractsSheet)
		assert.ElementsMatch(t, idsOf(w.contracts), column(contracts[1:], 0))
		payments := sheet(t, file, paymentsSheet)
		assert.Len(t, payments[1:], paymentsOf(w.contracts))
		assertNoDuplicatePayments(t, payments[1:])
	})

	t.Run("object storage down", func(t *testing.T) {
		rig.t = t
		notified := rig.notifiedOfFailure()
		rig.s3Link.cut()
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, page(1, 10))
		rig.process()
		failed := rig.row(id)
		require.Equal(t, export.UnloadStatusCreated, failed.Status)
		require.Contains(t, failed.LastError, "upload staging file to S3")
		require.NotEmpty(t, failed.StagingKey, "cleanup could not reach storage, so the row remembers the object")
		rig.ageStaging(id)
		rig.makeRetryDue(id)
		rig.process()
		held := rig.row(id)
		require.Equal(t, int32(1), held.Attempts, "a row holding an unconfirmed object is not retried: %s", held.LastError)

		rig.s3Link.restore()
		rig.ageStaging(id)
		rig.process() // removes the object, then retries while storage is up
		back := rig.row(id)
		require.Equal(t, export.UnloadStatusCompleted, back.Status, "storage came back within the attempts: %s", back.LastError)
		require.Equal(t, notified, rig.notifiedOfFailure())
	})

	t.Run("object storage stays down through every attempt", func(t *testing.T) {
		rig.t = t
		notified := rig.notifiedOfFailure()
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, page(1, 10))
		rig.s3Link.cut()
		for range 3 {
			rig.process()
			if rig.row(id).Status != export.UnloadStatusCreated {
				break
			}
			rig.s3Link.restore()
			rig.ageStaging(id)
			require.NoError(t, rig.cleanStaging())
			rig.makeRetryDue(id)
			rig.s3Link.cut()
		}
		rig.requireFailed(id, "upload staging file to S3")
		require.Equal(t, notified+1, rig.notifiedOfFailure())
		rig.s3Link.restore()
		rig.ageStaging(id)
		rig.process()
		require.Empty(t, rig.row(id).StagingKey)
		require.Empty(t, rig.stagingObjects())
	})

	t.Run("object storage drops mid-upload", func(t *testing.T) {
		rig.t = t
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
		rig.s3Link.after(2, rig.s3Link.cut)
		rig.process()
		row := rig.row(id)
		require.Equal(t, export.UnloadStatusCreated, row.Status, row.LastError)
		require.Contains(t, row.LastError, "upload staging file to S3")
		rig.s3Link.restore()
		rig.ageStaging(id)
		rig.makeRetryDue(id)
		rig.requireExported(id)
		file := rig.download(everyone, id)
		assert.Len(t, sheet(t, file, contractsSheet)[1:], len(w.contracts))
	})

	t.Run("snapshot deadline exceeded", func(t *testing.T) {
		rig.t = t
		notified := rig.notifiedOfFailure()
		fast := rig.worker
		rig.worker = rig.workerWithDeadline("e2e-slow-worker", 250*time.Millisecond)
		rig.analyticsLink.delay.Store(int64(100 * time.Millisecond))
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
		rig.process()
		rig.finishRetries(id)
		rig.analyticsLink.restore()
		rig.worker = fast
		rig.requireFailed(id, "deadline")
		require.Empty(t, rig.stagingObjects())
		require.Equal(t, notified+1, rig.notifiedOfFailure())
	})

	t.Run("a lease lost mid-export does not publish", func(t *testing.T) {
		rig.t = t
		messages := len(rig.telegram.directMessages())
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
		rig.analyticsLink.after(30, func() {
			_, err := rig.pool.Exec(rig.ctx, `UPDATE unload_requests SET lease_token = 'taken-over', locked_by = 'other-worker' WHERE id = $1`, id)
			assert.NoError(t, err)
		})
		rig.process()
		rig.analyticsLink.restore()
		row := rig.row(id)
		require.Equal(t, export.UnloadStatusInProgress, row.Status, "the row is the new owner's")
		require.Equal(t, "taken-over", row.LeaseToken)
		require.Empty(t, row.OutputKey)
		keys := rig.objectKeys("")
		require.False(t, slices.ContainsFunc(keys, func(key string) bool {
			return strings.Contains(key, fmt.Sprintf("_%d_", id)) && !strings.HasPrefix(key, ".staging/")
		}), "nothing published: %v", keys)
		require.Len(t, rig.telegram.directMessages(), messages, "the owner hears nothing from the losing worker")
		_, err := rig.pool.Exec(rig.ctx, `UPDATE unload_requests SET status = $1, lease_token = NULL, locked_by = NULL, locked_at = NULL WHERE id = $2`,
			int32(export.UnloadStatusCanceled), id)
		require.NoError(t, err)
		rig.ageStaging(id)
		require.NoError(t, rig.cleanStaging())
		require.Empty(t, rig.stagingObjects())
	})

	t.Run("a pinned build dropped by retention fails and retries on the new one", func(t *testing.T) {
		rig.t = t
		id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
		rig.analyticsLink.after(30, func() {
			rig.publishBuild("retention_a")
			rig.publishBuild("retention_b")
		})
		rig.process()
		rig.analyticsLink.restore()
		row := rig.row(id)
		require.Equal(t, export.UnloadStatusCreated, row.Status, "attempts %d: %s", row.Attempts, row.LastError)
		require.Contains(t, row.LastError, "analytics")
		rig.makeRetryDue(id)
		rig.requireExported(id)
		file := rig.download(everyone, id)
		assert.Len(t, sheet(t, file, contractsSheet)[1:], len(w.contracts))
	})
}

// heldCopy is object storage that takes a publish and lets go of the caller
// without finishing it: the store has the copy and keeps working after its
// client gave up. The copy itself is a real one, of a snapshot of the workbook,
// because the worker deletes the staging object when it stops.
type heldCopy struct {
	exports.S3
	entered chan string
	release chan struct{}
	landed  chan error
}

func (h *heldCopy) PublishObject(ctx context.Context, bucket, stagingKey, finalKey string) error {
	snapshot := "held/copy"
	if err := h.S3.PublishObject(ctx, bucket, stagingKey, snapshot); err != nil {
		return err
	}
	go func() {
		<-h.release
		background := context.Background()
		err := h.S3.PublishObject(background, bucket, snapshot, finalKey)
		h.landed <- errors.Join(err, h.S3.DeleteObject(background, bucket, snapshot))
	}()
	h.entered <- finalKey
	<-ctx.Done()
	return ctx.Err()
}

// TestLateCopyCannotOverwriteAPublishedExport plays the race: worker A's copy
// outlives A, reconciliation finds nothing and moves on, worker B publishes and
// completes, and only then does A's copy land.
func TestLateCopyCannotOverwriteAPublishedExport(t *testing.T) {
	rig := newE2ERig(t)
	early := newWorld()
	dumped := early.add(early.bin(), early.bin(), regionA, methodAuction, plannedTenM, day(fixtureYear, time.March, 3))
	early.plan(dumped, contract.Plan{Amount: 2 * plannedTenM})
	rig.ingest(early)
	rig.publishBuild("first")

	id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, fetchAll(nil))
	held := &heldCopy{entered: make(chan string, 1), release: make(chan struct{}), landed: make(chan error, 1)}
	workerA := rig.buildWorkerOn("worker-a", func(storage exports.S3) exports.S3 {
		held.S3 = storage
		return held
	})
	sweepA, cancelA := context.WithCancel(rig.ctx)
	defer cancelA()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_, _ = workerA.ProcessUnloadRequestsOnce(sweepA)
	}()
	keyA := <-held.entered

	// A's lease is lost and its renewal cancels it, with the copy still running.
	rig.expireLease(id)
	cancelA()
	<-stopped

	// Worker B's workbook differs: it reads a build with one more row.
	later := newWorld()
	later.next = 9_000_000
	added := later.add(later.bin(), later.bin(), regionA, methodAuction, plannedTenM, day(fixtureYear, time.July, 1))
	later.plan(added, contract.Plan{Amount: 2 * plannedTenM})
	rig.ingest(later)
	rig.publishBuild("second")
	rig.requireExported(id) // reconciles A's record, then exports as B
	completed := rig.row(id)
	require.NotEqual(t, keyA, completed.OutputKey)
	require.False(t, slices.Contains(rig.objectKeys(""), keyA), "reconciliation found nothing of A's")

	close(held.release)
	require.NoError(t, <-held.landed)
	require.True(t, slices.Contains(rig.objectKeys(""), keyA), "A's copy landed after everyone stopped looking")

	served := column(sheet(t, rig.download(everyone, id), singleSheet)[1:], 0)
	assert.ElementsMatch(t, []string{strconv.FormatInt(dumped.ID, 10), strconv.FormatInt(added.ID, 10)}, served,
		"the completed row still serves B's workbook")
	assert.Equal(t, completed.OutputKey, rig.row(id).OutputKey)

	var references int
	require.NoError(t, rig.pool.QueryRow(rig.ctx, `SELECT count(*) FROM unload_requests
		WHERE $1 IN (output_key, staging_key, publication_key)`, keyA).Scan(&references))
	assert.Zero(t, references, "nothing refers to A's object")

	// Storage removes what nothing refers to, after a completed row's object has
	// been served and retired.
	lifecycle, err := rig.rawS3.GetBucketLifecycleConfiguration(rig.ctx,
		&awss3.GetBucketLifecycleConfigurationInput{Bucket: aws.String(rig.bucket)})
	require.NoError(t, err)
	found := slices.ContainsFunc(lifecycle.Rules, func(rule types.LifecycleRule) bool {
		return rule.Filter != nil && aws.ToString(rule.Filter.Prefix) == export.UnloadObjectPrefix &&
			rule.Expiration != nil && aws.ToInt32(rule.Expiration.Days) == export.UnloadObjectLifetimeDays
	})
	assert.True(t, found, "abandoned attempts need the sweep: %+v", lifecycle.Rules)
	assert.True(t, strings.HasPrefix(keyA, export.UnloadObjectPrefix))
}

// TestRowsPublishedAtTheOldKeyKeepWorking holds an object at the deterministic
// key every attempt of a row used to share.
func TestRowsPublishedAtTheOldKeyKeepWorking(t *testing.T) {
	rig := newE2ERig(t)
	workbook := excelize.NewFile()
	content, err := workbook.WriteToBuffer()
	require.NoError(t, err)
	put := func(key string) {
		_, putErr := rig.rawS3.PutObject(rig.ctx, &awss3.PutObjectInput{
			Bucket: aws.String(rig.bucket), Key: aws.String(key), Body: bytes.NewReader(content.Bytes()),
		})
		require.NoError(t, putErr)
	}
	storageClient := s3adapter.NewAdapter(rig.rawS3, "", rig.bucket)

	const servedKey = "old-report_1_abcdef0123.xlsx"
	put(servedKey)
	served := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, page(1, 10))
	_, err = rig.pool.Exec(rig.ctx, `UPDATE unload_requests SET status = $1, output_bucket = $2, output_key = $3,
		output_expires_at = NOW() + INTERVAL '1 hour', created_notification_sent_at = NOW() WHERE id = $4`,
		int32(export.UnloadStatusCompleted), rig.bucket, servedKey, served)
	require.NoError(t, err)
	assert.Equal(t, []string{"Sheet1"}, rig.download(everyone, served).GetSheetList())

	const abandonedKey = "old-report_2_abcdef0123.xlsx"
	put(abandonedKey)
	abandoned := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, page(1, 10))
	_, err = rig.pool.Exec(rig.ctx, `UPDATE unload_requests SET status = $1, publication_bucket = $2, publication_key = $3,
		publication_token = 'old', publication_worker_id = 'old', publication_lease_token = 'old',
		publication_created_at = NOW() - INTERVAL '1 day' WHERE id = $4`,
		int32(export.UnloadStatusFailed), rig.bucket, abandonedKey, abandoned)
	require.NoError(t, err)
	_, err = rig.worker.ProcessUnloadPublicationCleanupOnce(rig.ctx)
	require.NoError(t, err)
	assert.False(t, slices.Contains(rig.objectKeys(""), abandonedKey), "reconciliation deletes by the recorded key")

	_, err = rig.pool.Exec(rig.ctx, `UPDATE unload_requests SET output_expires_at = NOW() - INTERVAL '1 second' WHERE id = $1`, served)
	require.NoError(t, err)
	retention := exports.NewRetentionService(exports.NewRetentionStore(rig.queries), storageClient)
	_, err = retention.DeleteExpired(rig.ctx)
	require.NoError(t, err)
	assert.False(t, slices.Contains(rig.objectKeys(""), servedKey), "retention deletes by the recorded key")
}

// TestExportWorkerCrashOnTheLastAttempt loses a worker that holds a row's last
// attempt: nobody is left to fail the row, so the next sweep must, and the
// owner must hear of it once, even if Telegram is away the first time.
func TestExportWorkerCrashOnTheLastAttempt(t *testing.T) {
	rig := newE2ERig(t)
	id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_SUPER_DUMPING, page(1, 10))
	for range exports.UnloadMaxAttempts {
		_, err := rig.store.ClaimNextUnloadRequest(rig.ctx, "crashed-worker", exports.UnloadLeaseDuration,
			exports.UnloadMaxAttempts, exports.UnloadDeadLetterBatchSize, exports.UnloadLeaseExpiredDiagnostic)
		require.NoError(t, err)
		rig.expireLease(id)
	}

	rig.telegram.setRefusal(errors.New("telegram is down"))
	rig.process()
	rig.requireFailed(id, exports.UnloadLeaseExpiredDiagnostic)
	require.Zero(t, rig.notifiedOfFailure())

	rig.telegram.setRefusal(nil)
	_, err := rig.pool.Exec(rig.ctx, `UPDATE unload_requests SET failure_notification_retry_not_before = NOW() - INTERVAL '1 second' WHERE id = $1`, id)
	require.NoError(t, err)
	rig.process()
	require.Equal(t, 1, rig.notifiedOfFailure(), "told after Telegram returned")

	rig.process()
	second := rig.buildWorker("e2e-second-worker")
	_, err = second.ProcessUnloadRequestsOnce(rig.ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, rig.notifiedOfFailure(), "told once, however many workers sweep")
}

// TestExportBeforeTheFirstBuild is the window after a deploy to a database
// without a build: a request ends with the reason on its row.
func TestExportBeforeTheFirstBuild(t *testing.T) {
	rig := newE2ERig(t)
	id := rig.requestUnload(everyone, pb.Indicator_INDICATOR_ALL, fetchAll(nil))
	rig.process()
	rig.finishRetries(id)
	rig.requireFailed(id, "no published build yet")
	assert.Equal(t, 1, rig.notifiedOfFailure())

	// The same window on the reads, against the real service.
	reads := rig.analytics.SuperDumpingReads()
	_, err := reads.Count(rig.ctx, export.GetIndicatorFilter{})
	require.ErrorIs(t, err, apperror.ErrAnalyticsNotBuilt)
	years, err := reads.AvailableYears(rig.ctx)
	require.NoError(t, err)
	assert.Empty(t, years)
	lastUpdated, err := reads.LastUpdatedAt(rig.ctx)
	require.NoError(t, err)
	assert.Nil(t, lastUpdated)
	_, err = rig.analytics.FactReads().ContractStates(rig.ctx, []int64{1})
	require.ErrorIs(t, err, apperror.ErrAnalyticsNotBuilt)
}

func (r *e2eRig) expireLease(id int64) {
	r.t.Helper()
	_, err := r.pool.Exec(r.ctx, `UPDATE unload_requests SET locked_at = NOW() - INTERVAL '1 day' WHERE id = $1`, id)
	require.NoError(r.t, err)
}

func (r *e2eRig) ageStaging(id int64) {
	r.t.Helper()
	_, err := r.pool.Exec(r.ctx, `
		UPDATE unload_requests SET staging_created_at = staging_created_at - INTERVAL '1 hour',
			staging_cleanup_retry_not_before = NULL WHERE id = $1`, id)
	require.NoError(r.t, err)
}

func (r *e2eRig) cleanStaging() error {
	_, err := r.worker.ProcessUnloadStagingCleanupOnce(r.ctx)
	return err
}

func (r *e2eRig) strangerContext() context.Context {
	r.t.Helper()
	var id int32
	err := r.pool.QueryRow(r.ctx, `INSERT INTO users (username, google_sub, google_email) VALUES ('e2e-stranger', 'stranger', 'stranger@example.kz')
		ON CONFLICT (username) DO UPDATE SET updated_at = NOW() RETURNING id`).Scan(&id)
	require.NoError(r.t, err)
	return r.contextOf(id, "e2e-stranger", everyone)
}
