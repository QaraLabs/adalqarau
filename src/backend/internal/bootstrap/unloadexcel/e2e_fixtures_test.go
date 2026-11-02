package unloadexcel_test

import (
	"fmt"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/QaraLabs/adalqarau/src/backend/internal/model/company"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/contract"
	"github.com/QaraLabs/adalqarau/src/backend/internal/model/region"
)

const (
	methodAuction  = "Аукцион"
	methodTender   = "Тендер"
	methodContest  = "Открытый конкурс"
	methodPrices   = "Запрос ценовых предложений"
	methodDirect   = "Из одного источника путем прямого заключения договора"
	fixtureYear    = 2025
	sourceLayout   = "2006-01-02 15:04:05"
	plannedTenM    = 10_000_000
	fillerContract = 4_500
	bulkDumpedRows = 4_100
	// The analytics page and the suspicious-contract page are the readers' caps.
	bulkAnomalyRows = 1_100
	bulkReviewRows  = 150
	// Enough of the same year and method for the roadmap indicators that compare
	// a contract with its cell.
	cellSize = 34
)

var (
	regionA = region.Astana.ToInt32()
	regionB = region.Almaty.ToInt32()
)

// world is the source data of a test: contracts and tenders as the portal
// returns them, ingested through the real ingest.
type world struct {
	contracts []*contract.Contract
	tenders   map[int64][]contract.TenderParticipant
	next      int64
	nextPlan  int64
	nextBIN   int64
	// marks names the rows of interest of each region.
	marks map[string]map[int32]*contract.Contract
}

func (w *world) mark(name string, c *contract.Contract) {
	if w.marks[name] == nil {
		w.marks[name] = map[int32]*contract.Contract{}
	}
	w.marks[name][c.RegionID] = c
}

func newWorld() *world {
	return &world{
		tenders: map[int64][]contract.TenderParticipant{}, marks: map[string]map[int32]*contract.Contract{},
		next: 1000, nextPlan: 500_000, nextBIN: 100_000_000_000,
	}
}

func (w *world) bin() string {
	w.nextBIN++
	return fmt.Sprint(w.nextBIN)
}

func day(year int, month time.Month, dayOfMonth int) string {
	return time.Date(year, month, dayOfMonth, 9, 0, 0, 0, time.UTC).Format(sourceLayout)
}

func card(bin, name string) company.Company {
	return company.Company{PID: 1, BIN: bin, NameRu: name}
}

// add stores a root contract signed on signed, of the kind nearly every
// indicator counts, and returns it for further detail.
func (w *world) add(customer, supplier string, regionID int32, method string, sum float64, signed string) *contract.Contract {
	w.next++
	w.contracts = append(w.contracts, &contract.Contract{
		ID: w.next, RootID: w.next, ContractNumberSys: fmt.Sprintf("N-%d", w.next), FinYear: fixtureYear, RegionID: regionID,
		CustomerBIN: customer, SupplierBIN: supplier, ContractSum: sum, FaktTradeName: method,
		LastUpdateDate: signed, CrDate: signed, SignDate: signed,
		RefContractStatusID: 390, RefContractYearTypeID: 1, RefContractTypeID: 1, RefSubjectTypeID: 2,
		Customer: card(customer, "Заказчик "+customer), Supplier: card(supplier, "Поставщик "+supplier),
		CustomerLegalAddress: "Адрес заказчика " + customer, SupplierLegalAddress: "Адрес поставщика " + supplier,
	})
	return w.contracts[len(w.contracts)-1]
}

func (w *world) plan(c *contract.Contract, item contract.Plan) {
	w.nextPlan++
	item.ID, item.ContractID, item.IsActive = w.nextPlan, c.ID, 1
	c.ContractUnits = append(c.ContractUnits, contract.Unit{Plans: &item})
}

func (w *world) pay(c *contract.Contract, sum float64, on string) {
	c.ContractPayments = append(c.ContractPayments, contract.Payment{
		ID: c.ID*10 + int64(len(c.ContractPayments)), ContractID: c.ID, PayDate: on, PaySum: sum, Currency: "KZT", Rate: 1,
	})
}

// filler adds ordinary contracts in two regions, two years, and three methods,
// each with two payments on one day and a later one, so that sheets span many
// batches and payment batches can end between payments of one instant.
func (w *world) filler(count int) {
	methods := []string{methodAuction, methodTender, methodContest}
	customer, supplier := w.bin(), w.bin()
	for i := range count {
		regionID := regionA
		if i%2 == 1 {
			regionID = regionB
		}
		c := w.add(customer, supplier, regionID, methods[i%3], 1_000, day(fixtureYear-(i%4)/3, time.March, 1+i%28))
		c.FinYear = fixtureYear - (i%4)/3
		c.RefContractYearTypeID = 2
		w.pay(c, 100, day(c.FinYear, time.April, 1+i%28))
		w.pay(c, 200, day(c.FinYear, time.April, 1+i%28))
		w.pay(c, 300, day(c.FinYear, time.May, 1+i%28))
	}
}

// exportWorld holds at least one row of every indicator in each of two regions.
func exportWorld() *world {
	w := newWorld()
	for _, regionID := range []int32{regionA, regionB} {
		w.indicatorRows(regionID)
	}
	w.cells()
	w.filler(fillerContract)
	w.bulkDumped(bulkDumpedRows)
	w.bulkAnomalies(bulkAnomalyRows)
	w.bulkReviews(bulkReviewRows)
	return w
}

func (w *world) indicatorRows(regionID int32) {
	suffix := fmt.Sprintf("%02d", regionID)
	on := day(fixtureYear, time.March, 3)

	dumped := w.add(w.bin(), w.bin(), regionID, methodAuction, plannedTenM, on)
	w.plan(dumped, contract.Plan{Amount: 2 * plannedTenM})
	w.mark("dumped", dumped)

	marginal := w.add(w.bin(), w.bin(), regionID, methodContest, plannedTenM, on)
	w.plan(marginal, contract.Plan{Amount: 1.02 * plannedTenM})
	w.mark("marginal", marginal)

	first := w.add(w.bin(), w.bin(), regionID, methodTender, plannedTenM, on)
	amended := w.add(first.CustomerBIN, first.SupplierBIN, regionID, methodTender, 2*plannedTenM, day(fixtureYear, time.June, 3))
	amended.RootID, amended.ParentID = first.ID, first.ID
	w.mark("amended", amended)

	pairCustomer, pairSupplier := w.bin(), w.bin()
	for range 5 {
		w.mark("pair", w.add(pairCustomer, pairSupplier, regionID, methodTender, 1_000, on))
	}

	early := w.add(w.bin(), w.bin(), regionID, methodTender, plannedTenM, on)
	w.pay(early, 1_000, day(fixtureYear, time.March, 4))
	w.mark("early", early)

	review := w.add(w.bin(), w.bin(), regionID, methodTender, 1_000, on)
	review.RefContractStatusID = 190
	w.mark("review", review)

	// Two direct awards to one supplier for one code, paid in one quarter.
	fragmentCustomer, fragmentSupplier := w.bin(), w.bin()
	for range 2 {
		part := w.add(fragmentCustomer, fragmentSupplier, regionID, methodDirect, 500_000, on)
		w.plan(part, contract.Plan{RefEnstruCode: "fragment" + suffix, RefUnitsCode: "796", Amount: 500_000})
		w.mark("fragment", part)
		w.pay(part, 500_000, day(fixtureYear, time.February, 5))
	}

	// Three items at one price and one ten times dearer.
	for _, price := range []float64{200_000, 200_000, 200_000, 2_000_000} {
		item := w.add(w.bin(), w.bin(), regionID, methodPrices, 1_000, on)
		w.plan(item, contract.Plan{
			RefEnstruCode: "priced" + suffix, RefUnitsCode: "796", Price: price, Amount: price, Count: 1, DescRu: "Товар",
		})
		w.mark("priced", item)
	}

	// Most of a year's payments in December.
	december := w.add(w.bin(), w.bin(), regionID, methodTender, plannedTenM, day(fixtureYear, time.January, 15))
	for dayOfMonth := 1; dayOfMonth <= 3; dayOfMonth++ {
		w.pay(december, plannedTenM/3+1, day(fixtureYear, time.December, dayOfMonth))
	}
	w.mark("december", december)

	duplicated := w.add(w.bin(), w.bin(), regionID, methodTender, 1_000, on)
	for range 2 {
		w.plan(duplicated, contract.Plan{
			RefEnstruCode: "double" + suffix, RefUnitsCode: "796", Price: 100, Amount: 100, Count: 1, DescRu: "Дубль",
		})
	}
	w.mark("doubled", duplicated)

	// One direct-award supplier takes all of a customer's category.
	directCustomer, directSupplier := w.bin(), w.bin()
	for range 3 {
		award := w.add(directCustomer, directSupplier, regionID, methodDirect, 5_000_000, on)
		w.plan(award, contract.Plan{RefEnstruCode: "77" + suffix + "0000", RefUnitsCode: "796", Amount: 5_000_000})
		w.mark("direct", award)
	}

	// One need bought twice within ninety days, both paid.
	needCustomer := w.bin()
	for offset := range 2 {
		need := w.add(needCustomer, w.bin(), regionID, methodTender, 1_000, day(fixtureYear, time.April, 1+offset*20))
		w.plan(need, contract.Plan{RefEnstruCode: "need" + suffix, RefUnitsCode: "796", Amount: 1_000, DescRu: "Потребность"})
		w.pay(need, 1_000, day(fixtureYear, time.June, 1))
		w.mark("need", need)
	}

	// One purchase split between two suppliers within thirty days.
	splitCustomer := w.bin()
	for offset := range 3 {
		split := w.add(splitCustomer, w.bin(), regionID, methodDirect, 300_000, day(fixtureYear, time.May, 1+offset*5))
		w.plan(split, contract.Plan{RefEnstruCode: "split" + suffix, RefUnitsCode: "796", Amount: 300_000, DescRu: "Закупка"})
		w.mark("split", split)
	}

	// Two suppliers sharing one e-mail.
	email := fmt.Sprintf("shared%s@example.kz", suffix)
	for range 2 {
		sharing := w.add(w.bin(), w.bin(), regionID, methodTender, 1_000, on)
		sharing.Supplier.Email = email
		w.mark("sharing", sharing)
	}

	// Two bidders meeting at three tenders, one of them winning each.
	left, right := w.bin(), w.bin()
	for index := range 3 {
		tender := 90_000 + int64(regionID)*100 + int64(index)
		won := w.add(w.bin(), left, regionID, methodTender, 1_000, on)
		won.TrdBuyID = tender
		w.mark("bidders", won)
		w.tenders[tender] = []contract.TenderParticipant{
			{ID: tender * 10, SupplierBIN: left, DateApply: on},
			{ID: tender*10 + 1, SupplierBIN: right, DateApply: on},
		}
	}
}

// cells adds the groups the roadmap indicators compare a contract with. They
// are national, so they are built once and their outlier sits in regionA.
func (w *world) cells() {
	on := day(fixtureYear, time.March, 3)

	// Thirty items of one code priced alike, and one far above them.
	for index := range cellSize {
		price := 1_000.0 + float64(index%2)
		if index == cellSize-1 {
			price = 1_000_000
		}
		item := w.add(w.bin(), w.bin(), regionA, methodPrices, price, on)
		w.plan(item, contract.Plan{RefEnstruCode: "unitcode", RefUnitsCode: "796", Price: price, Amount: price, Count: 1})
		w.mark("unit", item)
	}

	// A year and method where nearly every contract has an act, and one large
	// paid contract without one.
	for index := range cellSize {
		covered := w.add(w.bin(), w.bin(), regionA, "Конкурс с использованием рейтингово-балльной системы", 1_000, on)
		if index < cellSize-1 {
			covered.Acts = []contract.Act{{ID: covered.ID, TypeAct: 1, CreateDateAct: on, NumberAct: "A-1"}}
			continue
		}
		covered.ContractSum = plannedTenM
		w.pay(covered, plannedTenM, day(fixtureYear, time.March, 10))
		w.mark("unacted", covered)
	}

	// One prepayment far above a group that varies a little.
	for index := range cellSize {
		prepayment := 10.0 + float64(index%3)
		if index == cellSize-1 {
			prepayment = 90
		}
		advanced := w.add(w.bin(), w.bin(), regionA, "Аукцион (не ГЗ)", 1_000, on)
		w.plan(advanced, contract.Plan{
			RefEnstruCode: "prepaid", RefUnitsCode: "796", Amount: 1_000, Prepayment: prepayment, Count: 1, Price: 1_000, DescRu: "Аванс",
		})
		w.mark("prepaid", advanced)
	}
}

// bulkAnomalies adds more anomalies than one analytics page holds: one contract's
// items, most at a price and these at five times it. The dearer items deviate
// less than the other fixtures, so they sort after them.
func (w *world) bulkAnomalies(count int) {
	items := w.add(w.bin(), w.bin(), regionB, methodPrices, 1_000, day(fixtureYear, time.March, 3))
	items.RefContractYearTypeID = 2
	for index := range 2*count + 1 {
		price := 200_000.0
		if index < count {
			price = 1_000_000
		}
		w.plan(items, contract.Plan{RefEnstruCode: "bulkpriced", RefUnitsCode: "796", Price: price, Amount: price, Count: 2})
	}
}

// bulkReviews adds more suspicious contracts than the 100 one page of them holds.
func (w *world) bulkReviews(count int) {
	customer, supplier := w.bin(), w.bin()
	for range count {
		review := w.add(customer, supplier, regionB, methodTender, 1_000, day(fixtureYear, time.March, 3))
		review.RefContractStatusID = 190
		review.RefContractYearTypeID = 2
	}
}

// bulkDumped adds enough super-dumping rows that one export spans batches.
func (w *world) bulkDumped(count int) {
	customer, supplier := w.bin(), w.bin()
	for range count {
		dumped := w.add(customer, supplier, regionB, methodTender, plannedTenM, day(fixtureYear, time.March, 3))
		dumped.RefContractYearTypeID = 2
		w.plan(dumped, contract.Plan{Amount: 2 * plannedTenM})
	}
}

func (r *e2eRig) ingest(w *world) {
	r.t.Helper()
	contracts := make([]contract.Contract, 0, len(w.contracts))
	for _, c := range w.contracts {
		contracts = append(contracts, *c)
	}
	require.NoError(r.t, r.analytics.IngestContracts(r.ctx, contracts))
	for tender, participants := range w.tenders {
		require.NoError(r.t, r.analytics.IngestTenderParticipants(r.ctx, tender, participants))
	}
}

// matching returns the contracts keep accepts.
func (w *world) matching(keep func(*contract.Contract) bool) []*contract.Contract {
	var selected []*contract.Contract
	for _, c := range w.contracts {
		if keep(c) {
			selected = append(selected, c)
		}
	}
	return selected
}

// paymentsOf counts what a payments sheet must hold for these contracts.
func paymentsOf(contracts []*contract.Contract) int {
	total := 0
	for _, c := range contracts {
		total += len(c.ContractPayments)
	}
	return total
}
