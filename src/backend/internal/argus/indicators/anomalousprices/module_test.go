package anomalousprices_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/indicators/anomalousprices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/ingest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/argus/snapshot"
	argusv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/argus/v1"
)

// created is when the fixture contracts were created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

// item is an eligible planned item of one piece at the given price.
func item(id int64, code string, price float64, change func(*argusv1.ContractPlan)) *argusv1.ContractPlan {
	plan := &argusv1.ContractPlan{
		Id: id, RefEnstruCode: code, RefUnitsCode: "796", DescRu: "Бумага", ExtraDescRu: "А4",
		Price: price, Count: 1, Amount: price, IsActive: true,
	}
	if change != nil {
		change(plan)
	}
	return plan
}

// items are eligible planned items of one catalogue code at the prices,
// numbered from 1.
func items(code string, prices ...float64) []*argusv1.ContractPlan {
	plans := make([]*argusv1.ContractPlan, 0, len(prices))
	for i, price := range prices {
		plans = append(plans, item(int64(i+1), code, price, nil))
	}
	return plans
}

// contract is a root contract of 2025 with the items.
func contract(id int64, plans ...*argusv1.ContractPlan) *argusv1.ContractSnapshot {
	return &argusv1.ContractSnapshot{
		Contract: &argusv1.Contract{
			Id: id, RootId: id, LastUpdateDate: timestamppb.New(created), Crdate: timestamppb.New(created),
			ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-1",
		},
		Plans:    plans,
		Customer: &argusv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &argusv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
}

// reference is a usable reference price of 2025 for pieces of a code.
func reference(code string, median float64) *argusv1.ReferencePrice {
	return &argusv1.ReferencePrice{RefEnstruCode: code, RefUnitsCode: "796", Year: 2025, RecordCount: 3, MedianPrice: median}
}

// compute builds the indicator from the contracts and reference prices with
// the fixture thresholds: prices from 50, at least 20 percent from a median.
//
// modtest has no fixture for reference prices, so they are ingested after its
// run and the facts are frozen again before the step is computed.
func compute(t *testing.T, prices []*argusv1.ReferencePrice, contracts ...*argusv1.ContractSnapshot) *modtest.Built {
	t.Helper()
	ctx := context.Background()
	built := modtest.Run(t, modtest.Fixtures{Contracts: contracts})
	if err := ingest.NewStore(built.DB).ReferencePrices(ctx, prices); err != nil {
		t.Fatalf("ingest reference prices: %v", err)
	}
	return recompute(t, built)
}

// recompute freezes the facts again and computes the step.
func recompute(t *testing.T, built *modtest.Built) *modtest.Built {
	t.Helper()
	ctx := context.Background()
	if _, err := snapshot.Run(ctx, built.DB, built.BuildID); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := anomalousprices.Module.Validate(); err != nil {
		t.Fatalf("module: %v", err)
	}
	params := map[string]float64{"min_price": 50, "percentage_threshold": 20}
	if _, err := anomalousprices.Module.Compute(ctx, built.DB, built.BuildID, params); err != nil {
		t.Fatalf("compute: %v", err)
	}
	return built
}

// anomalies returns the rows of each catalogue code keyed by "contract/item".
func anomalies(t *testing.T, built *modtest.Built) map[string]map[string]map[string]any {
	t.Helper()
	selected := make(map[string]map[string]map[string]any)
	for _, row := range built.Rows(t, anomalousprices.Module.Tables[0]) {
		code, _ := row["ref_enstru_code"].(string)
		if selected[code] == nil {
			selected[code] = make(map[string]map[string]any)
		}
		selected[code][fmt.Sprintf("%v/%v", row["contract_id"], row["contract_plan_id"])] = row
	}
	return selected
}

// keys lists the anomalies of a code in a stable form for comparison.
func keys(rows map[string]map[string]any) string {
	var all []string
	for key := range rows {
		all = append(all, key)
	}
	// Each case has at most two anomalies.
	if len(all) == 2 && all[0] > all[1] {
		all[0], all[1] = all[1], all[0]
	}
	return fmt.Sprint(all)
}

func TestSelectsPricesFarFromTheMarketMedian(t *testing.T) {
	cases := []struct {
		name   string
		prices []float64
		want   string
	}{
		{"on the threshold above the median", []float64{100, 100, 120}, "[%d/3]"},
		{"on the threshold below the median", []float64{100, 100, 80}, "[%d/3]"},
		{"just inside the threshold", []float64{100, 100, 119.99, 80.01}, "[]"},
		// In floating point 120.24 is 19.99999999999999 percent above 100.2.
		{"on the threshold where floating point falls short", []float64{100.2, 100.2, 120.24}, "[%d/3]"},
		{"two prices are not a group", []float64{100, 200}, "[]"},
		// The median of 100, 100, 100.01, x is 100.005, and 20 percent above
		// it is 120.006.
		{"above a median between two prices", []float64{100, 100, 100.01, 120.01}, "[%d/4]"},
		{"below a median between two prices", []float64{100, 100, 100.01, 120}, "[]"},
		// A price under the minimum is not examined, but it is part of the
		// market: without the 40 the median of 100 and 130 would be 115.
		{"under the minimum price", []float64{100, 100, 40}, "[]"},
		{"under the minimum price, still compared with", []float64{40, 100, 130}, "[%d/3]"},
		{"on the minimum price", []float64{100, 100, 50}, "[%d/3]"},
	}

	contracts := make([]*argusv1.ContractSnapshot, 0, len(cases))
	for i, c := range cases {
		contracts = append(contracts, contract(int64(i+1), items(fmt.Sprintf("code-%d", i+1), c.prices...)...))
	}
	selected := anomalies(t, compute(t, nil, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := c.want
			if want != "[]" {
				want = fmt.Sprintf(want, i+1)
			}
			if got := keys(selected[fmt.Sprintf("code-%d", i+1)]); got != want {
				t.Errorf("selected %v, want %v", got, want)
			}
		})
	}
}

// Each case is a contract with items priced 100 and 130, and a third item
// priced 100 elsewhere. With the third item in the market the median is 100
// and 130 is an anomaly; without it there is no group.
func TestMarketIsEligibleItemsOfTheSameCodeUnitAndYear(t *testing.T) {
	cases := []struct {
		name     string
		third    func(*argusv1.ContractPlan)
		contract func(*argusv1.Contract)
		want     bool
	}{
		{name: "an eligible item", want: true},
		{name: "a deleted item", third: func(p *argusv1.ContractPlan) { p.IsDeleted = true }},
		{name: "an inactive item", third: func(p *argusv1.ContractPlan) { p.IsActive = false }},
		{name: "an item without a price", third: func(p *argusv1.ContractPlan) { p.Price = 0 }},
		{name: "an item of another unit", third: func(p *argusv1.ContractPlan) { p.RefUnitsCode = "166" }},
		{name: "an item of another financial year", contract: func(c *argusv1.Contract) { c.FinYear = 2024 }},
		{name: "an item of an amendment", contract: func(c *argusv1.Contract) { c.RootId, c.ParentId = 1, 1 }},
		{name: "an item of a deleted contract", contract: func(c *argusv1.Contract) { c.Deleted = true }},
		// Groups span regions.
		{name: "an item of another region", contract: func(c *argusv1.Contract) { c.RegionId = 8 }, want: true},
	}

	var contracts []*argusv1.ContractSnapshot
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts, contract(int64(100+i), items(code, 100, 130)...))
		other := contract(int64(200+i), item(3, code, 100, c.third))
		if c.contract != nil {
			c.contract(other.GetContract())
		}
		contracts = append(contracts, other)
	}
	selected := anomalies(t, compute(t, nil, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := keys(selected[fmt.Sprintf("code-%d", i+1)])
			want := "[]"
			if c.want {
				want = fmt.Sprintf("[%d/2]", 100+i)
			}
			if got != want {
				t.Errorf("selected %v, want %v", got, want)
			}
		})
	}
}

// Each case is a market of three items priced 100 and a fourth priced 130 in
// another contract, which is an anomaly unless it is not eligible itself.
func TestExaminesOnlyEligibleItems(t *testing.T) {
	cases := []struct {
		name     string
		fourth   func(*argusv1.ContractPlan)
		contract func(*argusv1.Contract)
		want     bool
	}{
		{name: "an eligible item", want: true},
		{name: "a deleted item", fourth: func(p *argusv1.ContractPlan) { p.IsDeleted = true }},
		{name: "an inactive item", fourth: func(p *argusv1.ContractPlan) { p.IsActive = false }},
		{name: "an item of an amendment", contract: func(c *argusv1.Contract) { c.RootId, c.ParentId = 1, 1 }},
		{name: "an item of a deleted contract", contract: func(c *argusv1.Contract) { c.Deleted = true }},
		// Unlike other indicators, this one asks nothing of the parent field.
		{name: "an item of a root contract that names a parent", contract: func(c *argusv1.Contract) { c.ParentId = 1 }, want: true},
	}

	var contracts []*argusv1.ContractSnapshot
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts, contract(int64(100+i), items(code, 100, 100, 100)...))
		other := contract(int64(200+i), item(4, code, 130, c.fourth))
		if c.contract != nil {
			c.contract(other.GetContract())
		}
		contracts = append(contracts, other)
	}
	selected := anomalies(t, compute(t, nil, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := keys(selected[fmt.Sprintf("code-%d", i+1)])
			want := "[]"
			if c.want {
				want = fmt.Sprintf("[%d/4]", 200+i)
			}
			if got != want {
				t.Errorf("selected %v, want %v", got, want)
			}
		})
	}
}

func TestIgnoresItemsWithoutCodeOrUnit(t *testing.T) {
	noCode := items("", 100, 100, 130)
	noUnit := items("code-1", 100, 100, 130)
	for _, plan := range noUnit {
		plan.RefUnitsCode = ""
	}
	prices := []*argusv1.ReferencePrice{reference("code-1", 10)}
	built := compute(t, prices, contract(1, noCode...), contract(2, noUnit...))
	if rows := built.Rows(t, anomalousprices.Module.Tables[0]); len(rows) != 0 {
		t.Errorf("selected %d items without a code or a unit", len(rows))
	}
}

// Each case is a single item priced 120, which has no market to compare
// with, and one reference price.
func TestComparesWithUsableReferencePrices(t *testing.T) {
	cases := []struct {
		name  string
		price float64
		ref   func(*argusv1.ReferencePrice)
		want  bool
	}{
		{name: "on the threshold", price: 120, want: true},
		{name: "just inside the threshold", price: 119.99},
		// 20 percent above 100.005 is 120.006: the half tiyn of the median counts.
		{name: "above a median between two prices", price: 120.01, ref: func(r *argusv1.ReferencePrice) { r.MedianPrice = 100.005 }, want: true},
		{name: "below a median between two prices", price: 120, ref: func(r *argusv1.ReferencePrice) { r.MedianPrice = 100.005 }},
		{name: "a report of two records", price: 120, ref: func(r *argusv1.ReferencePrice) { r.RecordCount = 2 }},
		{name: "a report without a median", price: 120, ref: func(r *argusv1.ReferencePrice) { r.MedianPrice = 0 }},
		{name: "a price of another year", price: 120, ref: func(r *argusv1.ReferencePrice) { r.Year = 2024 }},
		{name: "a price of another unit", price: 120, ref: func(r *argusv1.ReferencePrice) { r.RefUnitsCode = "166" }},
	}

	var contracts []*argusv1.ContractSnapshot
	var prices []*argusv1.ReferencePrice
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts, contract(int64(i+1), items(code, c.price)...))
		price := reference(code, 100)
		if c.ref != nil {
			c.ref(price)
		}
		prices = append(prices, price)
	}
	selected := anomalies(t, compute(t, prices, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := keys(selected[fmt.Sprintf("code-%d", i+1)])
			want := "[]"
			if c.want {
				want = fmt.Sprintf("[%d/1]", i+1)
			}
			if got != want {
				t.Errorf("selected %v, want %v", got, want)
			}
		})
	}
}

func TestMarketMedianIsTheBasisWhenBothDeviate(t *testing.T) {
	prices := []*argusv1.ReferencePrice{
		reference("both", 50),         // 130 is far from the market and from the reference
		reference("reference", 90),    // 115 is far from the reference only
		reference("market", 125),      // 130 is far from the market only
		reference("no-market", 1_000), // a single item: there is no market
	}
	selected := anomalies(t, compute(t, prices,
		contract(1, items("both", 100, 100, 130)...),
		contract(2, items("reference", 100, 100, 115)...),
		contract(3, items("market", 100, 100, 130)...),
		contract(4, items("no-market", 500)...),
	))

	cases := []struct {
		code, key string
		want      map[string]any
	}{
		{"both", "1/3", map[string]any{
			"compared_to_source": "goszakup", "median_price": 100.0, "deviation_pct": 30.0, "above_median": true,
			"goszakup_median_price": 100.0, "goszakup_deviation_pct": 30.0, "goszakup_group_size": int64(3),
			"enstru_median_price": 50.0, "enstru_deviation_pct": 160.0,
		}},
		{"reference", "2/3", map[string]any{
			"compared_to_source": "enstru", "median_price": 90.0, "deviation_pct": 2500.0 / 90, "above_median": true,
			"goszakup_median_price": 100.0, "goszakup_deviation_pct": 15.0, "goszakup_group_size": int64(3),
			"enstru_median_price": 90.0, "enstru_deviation_pct": 2500.0 / 90,
			// The comparable purchase belongs to the market median, which is
			// not the basis here.
			"median_contract_id": int64(0), "median_contract_plan_id": int64(0), "median_contract_price": 0.0,
		}},
		{"market", "3/3", map[string]any{
			"compared_to_source": "goszakup", "median_price": 100.0, "above_median": true,
			"enstru_median_price": 125.0, "enstru_deviation_pct": 4.0,
		}},
		{"no-market", "4/1", map[string]any{
			"compared_to_source": "enstru", "median_price": 1000.0, "deviation_pct": 50.0, "above_median": false,
			"goszakup_median_price": nil, "goszakup_deviation_pct": nil, "goszakup_group_size": int64(0),
		}},
	}
	for _, c := range cases {
		t.Run(c.code, func(t *testing.T) {
			row := selected[c.code][c.key]
			if row == nil {
				t.Fatalf("item %s is not selected; selected %v", c.key, keys(selected[c.code]))
			}
			for column, value := range c.want {
				if got := row[column]; got != value && !near(got, value) {
					t.Errorf("%s = %v, want %v", column, got, value)
				}
			}
		})
	}
	// The items priced 100 are 11 percent above the reference price.
	if got := len(selected["reference"]); got != 1 {
		t.Errorf("%d anomalies by the reference price, want 1", got)
	}
}

// near reports whether two floating-point values differ only by rounding.
func near(got, want any) bool {
	a, isFloat := got.(float64)
	b, wantFloat := want.(float64)
	if !isFloat || !wantFloat {
		return false
	}
	diff := a - b
	return diff < 1e-9 && diff > -1e-9
}

func TestUsesTheLatestReferencePrice(t *testing.T) {
	ctx := context.Background()
	built := modtest.Run(t, modtest.Fixtures{Contracts: []*argusv1.ContractSnapshot{contract(1, items("code-1", 120)...)}})
	store := ingest.NewStore(built.DB)
	for _, median := range []float64{100, 119} {
		if err := store.ReferencePrices(ctx, []*argusv1.ReferencePrice{reference("code-1", median)}); err != nil {
			t.Fatalf("ingest reference prices: %v", err)
		}
		// Prices are ordered by the millisecond they were ingested in.
		time.Sleep(5 * time.Millisecond)
	}
	if rows := recompute(t, built).Rows(t, anomalousprices.Module.Tables[0]); len(rows) != 0 {
		t.Fatalf("selected %d items, want none: 120 is within 20 percent of the latest price, 119", len(rows))
	}

	// Sending an earlier price again makes it the latest.
	if err := store.ReferencePrices(ctx, []*argusv1.ReferencePrice{reference("code-1", 100)}); err != nil {
		t.Fatalf("ingest reference prices: %v", err)
	}
	if rows := recompute(t, built).Rows(t, anomalousprices.Module.Tables[0]); len(rows) != 1 {
		t.Fatalf("selected %d items, want 1: 120 is 20 percent above the latest price, 100", len(rows))
	}
}

// Each case is one item of a single piece bought for 600000 among a market of
// pieces priced 1000. When its description names 500 pieces it is compared at
// 1200 a piece.
func TestComparesThePricePerPieceNamedInTheDescription(t *testing.T) {
	cases := []struct {
		name     string
		change   func(*argusv1.ContractPlan)
		quantity int64
		compared float64
		unit     string
	}{
		{name: "pieces", quantity: 500, compared: 1200, unit: "796"},
		{name: "a thousands separator", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланки 1 000 штук" }, quantity: 1000, compared: 600, unit: "796"},
		// Every character that is not a digit is a separator.
		{name: "a decimal point", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланки 2.5 шт" }, quantity: 25, compared: 24_000, unit: "796"},
		{name: "upper case", change: func(p *argusv1.ContractPlan) { p.DescRu = "БЛАНКИ 500ШТ." }, quantity: 500, compared: 1200, unit: "796"},
		{name: "copies", change: func(p *argusv1.ContractPlan) { p.DescRu = "Журнал, 500 экз." }, quantity: 500, compared: 1200, unit: "796"},
		{name: "pieces in Kazakh", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланк 500 дана" }, quantity: 500, compared: 1200, unit: "796"},
		{name: "in the extra description", change: func(p *argusv1.ContractPlan) {
			p.DescRu, p.ExtraDescRu = "Бланки", "в упаковке 500 шт"
		}, quantity: 500, compared: 1200, unit: "796"},
		{name: "the first quantity", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланки 500 шт, в пачке 100 шт" }, quantity: 500, compared: 1200, unit: "796"},
		// A set or a lot of pieces is compared with pieces.
		{name: "a set", change: func(p *argusv1.ContractPlan) { p.RefUnitsCode = "839" }, quantity: 500, compared: 1200, unit: "796"},
		{name: "a lot", change: func(p *argusv1.ContractPlan) { p.RefUnitsCode = "704" }, quantity: 500, compared: 1200, unit: "796"},
		{name: "the amount, not the price", change: func(p *argusv1.ContractPlan) { p.Amount = 750_000 }, quantity: 500, compared: 1500, unit: "796"},
		{name: "two pieces", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланки 2 шт" }, quantity: 2, compared: 300_000, unit: "796"},
		{name: "500000 pieces", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланки 500000 шт" }, quantity: 500_000, compared: 1.2, unit: "796"},

		{name: "one piece", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланки 1 шт" }, compared: 600_000, unit: "796"},
		{name: "500001 pieces", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланки 500001 шт" }, compared: 600_000, unit: "796"},
		{name: "no word for pieces", change: func(p *argusv1.ContractPlan) { p.DescRu = "Бланки 500 кг" }, compared: 600_000, unit: "796"},
		{name: "more than one unit bought", change: func(p *argusv1.ContractPlan) { p.Count = 2 }, compared: 600_000, unit: "796"},
		{name: "no amount", change: func(p *argusv1.ContractPlan) { p.Amount = 0 }, compared: 600_000, unit: "796"},
		{name: "a unit that is not a piece, a set, or a lot", change: func(p *argusv1.ContractPlan) { p.RefUnitsCode = "166" }, compared: 600_000, unit: "166"},
	}

	var contracts []*argusv1.ContractSnapshot
	var prices []*argusv1.ReferencePrice
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts, contract(int64(100+i), items(code, 1000, 1000, 1000)...))
		bought := item(1, code, 600_000, func(p *argusv1.ContractPlan) { p.DescRu, p.ExtraDescRu = "Бланки 500 шт", "" })
		if c.change != nil {
			c.change(bought)
		}
		contracts = append(contracts, contract(int64(200+i), bought))
		// Kilograms have no market in the fixtures; a reference price makes
		// that item comparable.
		prices = append(prices, &argusv1.ReferencePrice{RefEnstruCode: code, RefUnitsCode: "166", Year: 2025, RecordCount: 3, MedianPrice: 1000})
	}
	selected := anomalies(t, compute(t, prices, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row := selected[fmt.Sprintf("code-%d", i+1)][fmt.Sprintf("%d/1", 200+i)]
			if row == nil {
				t.Fatal("the item is not selected")
			}
			comparedTo := "actual price"
			if c.quantity > 0 {
				comparedTo = "effective compared price from description"
			}
			want := map[string]any{
				"extracted_quantity": c.quantity, "compared_price": c.compared, "compared_unit_code": c.unit,
				"compared_to": comparedTo, "actual_price": 600_000.0, "median_price": 1000.0,
			}
			for column, value := range want {
				if got := row[column]; got != value && !near(got, value) {
					t.Errorf("%s = %v, want %v", column, got, value)
				}
			}
		})
	}
}

// A price per piece on the threshold is compared without dividing: 400 for
// three pieces is 133.333… a piece, which no decimal holds.
func TestPricePerPieceIsComparedExactly(t *testing.T) {
	cases := []struct {
		name   string
		amount float64
		median float64
		want   bool
	}{
		// 360 for three pieces is 120 a piece, 20 percent above 100.
		{"on the threshold", 360, 100, true},
		{"just inside the threshold", 359.99, 100, false},
		// 20 percent above 111.11 is 133.332 a piece, 399.996 for three.
		{"above a threshold between two amounts", 400, 111.11, true},
		{"below a threshold between two amounts", 399.99, 111.11, false},
	}

	var contracts []*argusv1.ContractSnapshot
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts,
			contract(int64(100+i), items(code, c.median, c.median, c.median)...),
			contract(int64(200+i), item(1, code, c.amount, func(p *argusv1.ContractPlan) {
				p.DescRu, p.ExtraDescRu = "Бланки 3 шт", ""
			})),
		)
	}
	selected := anomalies(t, compute(t, nil, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := keys(selected[fmt.Sprintf("code-%d", i+1)])
			want := "[]"
			if c.want {
				want = fmt.Sprintf("[%d/1]", 200+i)
			}
			if got != want {
				t.Errorf("selected %v, want %v", got, want)
			}
		})
	}
}

func TestDescribesTheAnomalyAndItsComparablePurchase(t *testing.T) {
	second := contract(2,
		item(7, "code-1", 110, func(p *argusv1.ContractPlan) { p.DescRu, p.ExtraDescRu = " Картон ", "" }),
		item(9, "code-1", 90, func(p *argusv1.ContractPlan) { p.DescRu, p.ExtraDescRu = "", "А3" }),
	)
	second.Contract.RegionId = 8
	second.Contract.CustomerBin, second.Contract.SupplierBin = "100000000002", "200000000002"
	second.Customer = &argusv1.Company{Pid: 3, Bin: "100000000002", NameRu: "Школа"}
	second.Supplier = &argusv1.Company{Pid: 4, Bin: "200000000002", NameRu: "ТОО Лютик"}
	built := compute(t, []*argusv1.ReferencePrice{reference("code-1", 95)},
		// The market is 90, 100, 110, 150: the median is 105, and 100 and 110
		// are equally near to it.
		contract(1, item(8, "code-1", 100, nil), item(5, "code-1", 150, nil)),
		second,
		// Another market: its items are not compared with.
		contract(3, items("code-2", 150, 150, 150)...),
	)

	rows := built.Rows(t, anomalousprices.Module.Tables[0])
	if len(rows) != 1 {
		t.Fatalf("got %d anomalies, want 1", len(rows))
	}
	want := map[string]any{
		"contract_id": int64(1), "contract_plan_id": int64(5),
		"ref_enstru_code": "code-1", "ref_enstru_name": "Бумага — А4", "ref_units_code": "796",
		"actual_price": 150.0, "extracted_quantity": int64(0), "compared_price": 150.0,
		"compared_unit_code": "796", "compared_to": "actual price",
		"compared_to_source": "goszakup", "median_price": 105.0, "above_median": true,
		"goszakup_median_price": 105.0, "goszakup_group_size": int64(4),
		"enstru_median_price": 95.0,
		// Of the two middle items, 8 priced 100 and 7 priced 110, the one
		// with the smaller identifier stands for the median.
		"median_contract_id": int64(2), "median_contract_plan_id": int64(7),
		"median_customer_bin": "100000000002", "median_supplier_bin": "200000000002",
		"median_ref_enstru_name": "Картон", "median_contract_price": 110.0,
		"customer_bin": "100000000001", "customer_name": "Акимат",
		"supplier_bin": "200000000001", "supplier_name": "ТОО Ромашка",
		"region_id": int64(7), "year": int64(2025), "fakt_trade_name": "Открытый конкурс",
		"trd_buy_id": int64(9001), "trd_buy_number_anno": "ANNO-1",
	}
	for column, value := range want {
		if rows[0][column] != value {
			t.Errorf("%s = %v, want %v", column, rows[0][column], value)
		}
	}
	for column, value := range map[string]float64{
		"deviation_pct": 4500.0 / 105, "goszakup_deviation_pct": 4500.0 / 105, "enstru_deviation_pct": 5500.0 / 95,
	} {
		if !near(rows[0][column], value) {
			t.Errorf("%s = %v, want %v", column, rows[0][column], value)
		}
	}
	if got, _ := rows[0]["contract_date"].(time.Time); !got.Equal(created) {
		t.Errorf("contract_date = %v, want %v", rows[0]["contract_date"], created)
	}
}

// With an odd number of prices the middle one is the median, and the item at
// that price with the smallest identifier stands for it.
func TestComparablePurchaseIsTheMiddleItem(t *testing.T) {
	built := compute(t, nil,
		contract(1, item(4, "code-1", 90, nil), item(6, "code-1", 100, nil), item(2, "code-1", 150, nil)),
		// Identifiers repeat across contracts: the same item 6 at the same price.
		contract(2, item(6, "code-1", 100, nil), item(3, "code-1", 100, nil)),
	)
	rows := built.Rows(t, anomalousprices.Module.Tables[0])
	if len(rows) != 1 {
		t.Fatalf("got %d anomalies, want 1", len(rows))
	}
	if got := fmt.Sprintf("%v/%v", rows[0]["median_contract_id"], rows[0]["median_contract_plan_id"]); got != "2/3" {
		t.Errorf("comparable purchase is %s, want 2/3", got)
	}
}

// TestParityOnSlice computes the indicator on the real-data slice with
// production thresholds. Compare the table with PostgreSQL afterwards; see
// src/backend/internal/argus/PORTING.md. The slice build must hold reference prices: the
// snapshot statement of reference prices has to have run in it.
func TestParityOnSlice(t *testing.T) {
	built := modtest.OnSlice(t, modtest.Step{
		Module: anomalousprices.Module,
		Params: map[string]float64{"min_price": 100_000, "percentage_threshold": 15},
	})
	if rows := built.Rows(t, anomalousprices.Module.Tables[0]); len(rows) == 0 {
		t.Fatal("no rows on the slice")
	}
}

// rowIDs returns the identifier of every row in the order given. An
// identifier is a non-negative integer of at most 53 bits, so that a
// JavaScript number and a spreadsheet hold it exactly, and no two rows share
// one.
func rowIDs(t *testing.T, rows []map[string]any) []int64 {
	t.Helper()
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		id, ok := row["id"].(int64)
		if !ok || id < 0 || id >= 1<<53 {
			t.Fatalf("id = %v, want a non-negative integer of at most 53 bits", row["id"])
		}
		if slices.Contains(ids, id) {
			t.Fatalf("id %d is on more than one row", id)
		}
		ids = append(ids, id)
	}
	return ids
}

func TestRowsKeepADistinctIdentifierAcrossBuilds(t *testing.T) {
	build := func() []int64 {
		built := compute(t, nil,
			contract(1, items("code-1", 100, 100, 120)...),
			contract(2, items("code-2", 100, 100, 120)...),
		)
		return rowIDs(t, built.Rows(t, anomalousprices.Module.Tables[0]))
	}
	first, second := build(), build()
	if len(first) != 2 {
		t.Fatalf("%d rows, want 2", len(first))
	}
	if !slices.Equal(first, second) {
		t.Errorf("identifiers changed between builds of the same facts: %v, then %v", first, second)
	}
}
