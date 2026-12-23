package anomalousprices_test

import (
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/anomalousprices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/ingest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/module"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/snapshot"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

// created is when the fixture contracts were created: noon in Almaty.
var created = time.Date(2025, 3, 1, 7, 0, 0, 0, time.UTC)

// item is an eligible planned item of one piece at the given price.
func item(id int64, code string, price float64, change func(*analyticsv1.ContractPlan)) *analyticsv1.ContractPlan {
	plan := &analyticsv1.ContractPlan{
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
func items(code string, prices ...float64) []*analyticsv1.ContractPlan {
	plans := make([]*analyticsv1.ContractPlan, 0, len(prices))
	for i, price := range prices {
		plans = append(plans, item(int64(i+1), code, price, nil))
	}
	return plans
}

// same is the price repeated count times.
func same(price float64, count int) []float64 {
	return slices.Repeat([]float64{price}, count)
}

// spread is a group of 30 with the last price given: ten prices of 100, ten of
// 200, and nine of 400. Its quartiles are 100 and 400 and its median 200, so
// its fence is 400 * (400 / 100) ^ 1.5 = 3200.
func spread(last float64) []float64 {
	return slices.Concat(same(100, 10), same(200, 10), same(400, 9), []float64{last})
}

// contract is a root contract of 2025 with the items.
func contract(id int64, plans ...*analyticsv1.ContractPlan) *analyticsv1.ContractSnapshot {
	return &analyticsv1.ContractSnapshot{
		Contract: &analyticsv1.Contract{
			Id: id, RootId: id, LastUpdateDate: timestamppb.New(created), Crdate: timestamppb.New(created),
			ContractSum: 100_000, FinYear: 2025, RegionId: 7,
			CustomerBin: "100000000001", SupplierBin: "200000000001",
			FaktTradeName: "Открытый конкурс", TrdBuyId: 9000 + id, TrdBuyNumberAnno: "ANNO-1",
		},
		Plans:    plans,
		Customer: &analyticsv1.Company{Pid: 1, Bin: "100000000001", NameRu: "Акимат"},
		Supplier: &analyticsv1.Company{Pid: 2, Bin: "200000000001", NameRu: "ТОО Ромашка"},
	}
}

// reference is a usable reference price of 2025 for pieces of a code.
func reference(code string, median float64) *analyticsv1.ReferencePrice {
	return &analyticsv1.ReferencePrice{RefEnstruCode: code, RefUnitsCode: "796", Year: 2025, RecordCount: 3, MedianPrice: median}
}

// params are the fixture thresholds: prices from 50, at least 20 percent above
// the median and at the fence of a group of at least 30.
var params = map[string]float64{
	"min_price": 50, "percentage_threshold": 20, "min_group_size": 30, "fence_multiplier": 1.5,
}

// compute builds the indicator from the contracts and reference prices with
// the fixture thresholds.
//
// modtest has no fixture for reference prices, so they are ingested after its
// run and the facts are frozen again before the step is computed.
func compute(t *testing.T, prices []*analyticsv1.ReferencePrice, contracts ...*analyticsv1.ContractSnapshot) *modtest.Built {
	t.Helper()
	ctx := context.Background()
	built := modtest.Run(t, modtest.Fixtures{Contracts: contracts})
	if err := ingest.NewStore(built.DB).ReferencePrices(ctx, prices); err != nil {
		t.Fatalf("ingest reference prices: %v", err)
	}
	return recompute(t, built, params)
}

// recompute freezes the facts again and computes the step.
func recompute(t *testing.T, built *modtest.Built, params map[string]float64) *modtest.Built {
	t.Helper()
	ctx := context.Background()
	if _, err := snapshot.Run(ctx, built.DB, built.BuildID); err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := anomalousprices.Module.Validate(); err != nil {
		t.Fatalf("module: %v", err)
	}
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

func TestSelectsPricesAtTheFenceAndAboveTheMedian(t *testing.T) {
	cases := []struct {
		name   string
		prices []float64
		want   string
	}{
		{"on the fence", spread(3200), "[%d/30]"},
		{"a tiyn under the fence", spread(3199.99), "[]"},
		// 100 * (100 / 40) ^ 1.5 is 395.2847…, so 395.29 is the lowest price
		// in whole tiyn at the fence.
		{"above a fence between two prices", slices.Concat(same(40, 8), same(100, 21), []float64{395.29}), "[%d/30]"},
		{"below a fence between two prices", slices.Concat(same(40, 8), same(100, 21), []float64{395.28}), "[]"},

		{"a group of 30", slices.Concat(same(100, 29), []float64{1_000_000}), "[%d/30]"},
		{"a group of 29", slices.Concat(same(100, 28), []float64{1_000_000}), "[]"},

		// With equal quartiles the fence is the upper quartile itself, and the
		// distance from the median decides.
		{"equal quartiles, on the threshold", slices.Concat(same(100, 29), []float64{120}), "[%d/30]"},
		{"equal quartiles, just inside the threshold", slices.Concat(same(100, 29), []float64{119.99}), "[]"},
		{"equal quartiles, every price the same", same(100, 30), "[]"},
		// In floating point 120.24 is 19.99999999999999 percent above 100.2.
		{"on the threshold where floating point falls short", slices.Concat(same(100.2, 29), []float64{120.24}), "[%d/30]"},
		// The median is 100.005, and 20 percent above it is 120.006.
		{"above a median between two prices", slices.Concat(same(100, 15), same(100.01, 14), []float64{120.01}), "[%d/30]"},
		{"below a median between two prices", slices.Concat(same(100, 15), same(100.01, 14), []float64{120}), "[]"},

		{"a low price", slices.Concat(same(100, 29), []float64{50}), "[]"},
		{"a low price in a group with a spread", spread(50), "[]"},

		{"under the minimum price", slices.Concat(same(10, 29), []float64{49.99}), "[]"},
		{"on the minimum price", slices.Concat(same(10, 29), []float64{50}), "[%d/30]"},

		// The fence of such a group is above every price that can be stored.
		{"a spread beyond every price", slices.Concat(same(0.01, 10), same(1e15, 20)), "[]"},
	}

	contracts := make([]*analyticsv1.ContractSnapshot, 0, len(cases))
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

// One code covers goods that differ in price many times over. Being far from
// the median is then ordinary: a distance of 20 percent holds for nearly every
// item, while the fence follows the spread and leaves only the extreme one.
func TestASkewedGroupHasFewAnomalies(t *testing.T) {
	prices := make([]float64, 0, 41)
	for i := range 40 {
		prices = append(prices, math.Round(100*math.Pow(1.15, float64(i))*100)/100)
	}
	// The quartiles are the prices with exponents 10 and 30, so the fence is at
	// the exponent 30 + 1.5 * 20 = 60.
	prices = append(prices, math.Round(100*math.Pow(1.15, 61)*100)/100)

	far := 0
	for _, price := range prices {
		if median := prices[20]; math.Abs(price-median) >= 0.2*median {
			far++
		}
	}
	if far < 35 {
		t.Fatalf("%d of %d prices are 20 percent away from the median, want nearly all", far, len(prices))
	}
	selected := anomalies(t, compute(t, nil, contract(1, items("code-1", prices...)...)))
	if got := keys(selected["code-1"]); got != "[1/41]" {
		t.Errorf("selected %v, want only the dearest item", got)
	}
}

func TestParametersMoveTheBoundary(t *testing.T) {
	built := compute(t, nil, contract(1, items("code-1", spread(3200)...)...))
	cases := []struct {
		name     string
		change   map[string]float64
		selected int
		boundary float64
	}{
		{"as configured", nil, 1, 3200},
		{"a wider fence", map[string]float64{"fence_multiplier": 2}, 0, 0},
		// 400 * 4 ^ 1.
		{"a narrower fence", map[string]float64{"fence_multiplier": 1}, 1, 1600},
		// 200 and 1400 percent of it, above that narrower fence.
		{"a greater distance from the median", map[string]float64{"fence_multiplier": 1, "percentage_threshold": 1400}, 1, 3000},
		{"a distance from the median beyond the fence", map[string]float64{"percentage_threshold": 1501}, 0, 0},
		{"a larger group", map[string]float64{"min_group_size": 31}, 0, 0},
		{"a higher minimum price", map[string]float64{"min_price": 3201}, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			changed := maps.Clone(params)
			maps.Copy(changed, c.change)
			rows := recompute(t, built, changed).Rows(t, anomalousprices.Module.Tables[0])
			if len(rows) != c.selected {
				t.Fatalf("selected %d items, want %d", len(rows), c.selected)
			}
			if c.selected > 0 && rows[0]["goszakup_boundary_price"] != c.boundary {
				t.Errorf("boundary = %v, want %v", rows[0]["goszakup_boundary_price"], c.boundary)
			}
		})
	}
}

// Each case is a contract with 28 items priced 100 and one priced 130, and one
// more item priced 100 elsewhere. With that item in the group there are 30
// prices and 130 is an anomaly; without it there is no group.
func TestGroupIsEligibleItemsOfTheSameCodeUnitAndYear(t *testing.T) {
	cases := []struct {
		name     string
		last     func(*analyticsv1.ContractPlan)
		contract func(*analyticsv1.Contract)
		want     bool
	}{
		{name: "an eligible item", want: true},
		{name: "a deleted item", last: func(p *analyticsv1.ContractPlan) { p.IsDeleted = true }},
		{name: "an inactive item", last: func(p *analyticsv1.ContractPlan) { p.IsActive = false }},
		{name: "an item without a price", last: func(p *analyticsv1.ContractPlan) { p.Price = 0 }},
		{name: "an item of another unit", last: func(p *analyticsv1.ContractPlan) { p.RefUnitsCode = "166" }},
		{name: "an item of another financial year", contract: func(c *analyticsv1.Contract) { c.FinYear = 2024 }},
		{name: "an item of an amendment", contract: func(c *analyticsv1.Contract) { c.RootId, c.ParentId = 1, 1 }},
		{name: "an item of a root contract that names a parent", contract: func(c *analyticsv1.Contract) { c.ParentId = 1 }},
		{name: "an item of a deleted contract", contract: func(c *analyticsv1.Contract) { c.Deleted = true }},
		// Groups span regions.
		{name: "an item of another region", contract: func(c *analyticsv1.Contract) { c.RegionId = 8 }, want: true},
		// A price under the minimum is not examined, but it is part of the group.
		{name: "an item under the minimum price", last: func(p *analyticsv1.ContractPlan) { p.Price = 40 }, want: true},
	}

	var contracts []*analyticsv1.ContractSnapshot
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts, contract(int64(100+i), items(code, append(same(100, 28), 130)...)...))
		other := contract(int64(200+i), item(30, code, 100, c.last))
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
				want = fmt.Sprintf("[%d/29]", 100+i)
			}
			if got != want {
				t.Errorf("selected %v, want %v", got, want)
			}
		})
	}
}

// Each case is a group of 30 items priced 100 and one more priced 130 in
// another contract, which is an anomaly unless it is not eligible itself.
func TestExaminesOnlyEligibleItems(t *testing.T) {
	cases := []struct {
		name     string
		last     func(*analyticsv1.ContractPlan)
		contract func(*analyticsv1.Contract)
		want     bool
	}{
		{name: "an eligible item", want: true},
		{name: "a deleted item", last: func(p *analyticsv1.ContractPlan) { p.IsDeleted = true }},
		{name: "an inactive item", last: func(p *analyticsv1.ContractPlan) { p.IsActive = false }},
		{name: "an item of an amendment", contract: func(c *analyticsv1.Contract) { c.RootId, c.ParentId = 1, 1 }},
		{name: "an item of a deleted contract", contract: func(c *analyticsv1.Contract) { c.Deleted = true }},
		{name: "an item of a root contract that names a parent", contract: func(c *analyticsv1.Contract) { c.ParentId = 1 }},
	}

	var contracts []*analyticsv1.ContractSnapshot
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts, contract(int64(100+i), items(code, same(100, 30)...)...))
		other := contract(int64(200+i), item(31, code, 130, c.last))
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
				want = fmt.Sprintf("[%d/31]", 200+i)
			}
			if got != want {
				t.Errorf("selected %v, want %v", got, want)
			}
		})
	}
}

func TestIgnoresItemsWithoutCodeOrUnit(t *testing.T) {
	noCode := items("", append(same(100, 30), 130)...)
	noUnit := items("code-1", append(same(100, 30), 130)...)
	for _, plan := range noUnit {
		plan.RefUnitsCode = ""
	}
	prices := []*analyticsv1.ReferencePrice{reference("code-1", 10)}
	built := compute(t, prices, contract(1, noCode...), contract(2, noUnit...))
	if rows := built.Rows(t, anomalousprices.Module.Tables[0]); len(rows) != 0 {
		t.Errorf("selected %d items without a code or a unit", len(rows))
	}
}

// A reference price is a median without a distribution, so it makes no item an
// anomaly, however far the item is from it.
func TestReferencePriceAloneMakesNoAnomaly(t *testing.T) {
	prices := []*analyticsv1.ReferencePrice{reference("no-group", 100), reference("ordinary", 1), reference("low", 1_000_000)}
	built := compute(t, prices,
		contract(1, items("no-group", 500)...),
		contract(2, items("ordinary", append(same(100, 29), 110)...)...),
		contract(3, items("low", append(same(100, 29), 50)...)...),
	)
	if rows := built.Rows(t, anomalousprices.Module.Tables[0]); len(rows) != 0 {
		t.Errorf("selected %d items by the reference price, want none", len(rows))
	}
}

// Each case is an item priced 150 in a group of items priced 100, and one
// reference price of 100, shown only where it is usable.
func TestShowsAUsableReferencePrice(t *testing.T) {
	cases := []struct {
		name      string
		ref       func(*analyticsv1.ReferencePrice)
		median    any
		deviation any
	}{
		{name: "below the price", median: 100.0, deviation: 50.0},
		{name: "above the price", ref: func(r *analyticsv1.ReferencePrice) { r.MedianPrice = 200 }, median: 200.0, deviation: -25.0},
		{name: "between two prices", ref: func(r *analyticsv1.ReferencePrice) { r.MedianPrice = 100.005 }, median: 100.005, deviation: 4999.5 / 100.005},
		{name: "a report of two records", ref: func(r *analyticsv1.ReferencePrice) { r.RecordCount = 2 }},
		{name: "a report without a median", ref: func(r *analyticsv1.ReferencePrice) { r.MedianPrice = 0 }},
		{name: "a price of another year", ref: func(r *analyticsv1.ReferencePrice) { r.Year = 2024 }},
		{name: "a price of another unit", ref: func(r *analyticsv1.ReferencePrice) { r.RefUnitsCode = "166" }},
	}

	var contracts []*analyticsv1.ContractSnapshot
	var prices []*analyticsv1.ReferencePrice
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts, contract(int64(i+1), items(code, append(same(100, 29), 150)...)...))
		price := reference(code, 100)
		if c.ref != nil {
			c.ref(price)
		}
		prices = append(prices, price)
	}
	selected := anomalies(t, compute(t, prices, contracts...))
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row := selected[fmt.Sprintf("code-%d", i+1)][fmt.Sprintf("%d/30", i+1)]
			if row == nil {
				t.Fatal("the item is not selected")
			}
			for column, value := range map[string]any{"enstru_median_price": c.median, "enstru_deviation_pct": c.deviation} {
				if got := row[column]; got != value && !near(got, value) {
					t.Errorf("%s = %v, want %v", column, got, value)
				}
			}
		})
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

func TestShowsTheLatestReferencePrice(t *testing.T) {
	ctx := context.Background()
	built := modtest.Run(t, modtest.Fixtures{Contracts: []*analyticsv1.ContractSnapshot{
		contract(1, items("code-1", append(same(100, 29), 150)...)...),
	}})
	store := ingest.NewStore(built.DB)
	// Sending an earlier price again makes it the latest.
	for _, median := range []float64{100, 119, 100} {
		if err := store.ReferencePrices(ctx, []*analyticsv1.ReferencePrice{reference("code-1", median)}); err != nil {
			t.Fatalf("ingest reference prices: %v", err)
		}
		// Prices are ordered by the millisecond they were ingested in.
		time.Sleep(5 * time.Millisecond)
		rows := recompute(t, built, params).Rows(t, anomalousprices.Module.Tables[0])
		if len(rows) != 1 || rows[0]["enstru_median_price"] != median {
			t.Fatalf("got %v, want one anomaly with the reference price %v", rows, median)
		}
	}
}

// Each case is one item of a single piece bought for 600000 in a group of
// pieces priced 1000. When its description names 500 pieces it is compared at
// 1200 a piece, which is the boundary.
func TestComparesThePricePerPieceNamedInTheDescription(t *testing.T) {
	cases := []struct {
		name     string
		change   func(*analyticsv1.ContractPlan)
		quantity int64
		compared float64
		unit     string
	}{
		{name: "pieces", quantity: 500, compared: 1200, unit: "796"},
		{name: "a thousands separator", change: func(p *analyticsv1.ContractPlan) { p.DescRu, p.Amount = "Бланки 1 000 штук", 1_200_000 }, quantity: 1000, compared: 1200, unit: "796"},
		// Every character that is not a digit is a separator.
		{name: "a decimal point", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "Бланки 2.5 шт" }, quantity: 25, compared: 24_000, unit: "796"},
		{name: "upper case", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "БЛАНКИ 500ШТ." }, quantity: 500, compared: 1200, unit: "796"},
		{name: "copies", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "Журнал, 500 экз." }, quantity: 500, compared: 1200, unit: "796"},
		{name: "pieces in Kazakh", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "Бланк 500 дана" }, quantity: 500, compared: 1200, unit: "796"},
		{name: "in the extra description", change: func(p *analyticsv1.ContractPlan) {
			p.DescRu, p.ExtraDescRu = "Бланки", "в упаковке 500 шт"
		}, quantity: 500, compared: 1200, unit: "796"},
		{name: "the first quantity", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "Бланки 500 шт, в пачке 100 шт" }, quantity: 500, compared: 1200, unit: "796"},
		// A set or a lot of pieces is compared with pieces.
		{name: "a set", change: func(p *analyticsv1.ContractPlan) { p.RefUnitsCode = "839" }, quantity: 500, compared: 1200, unit: "796"},
		{name: "a lot", change: func(p *analyticsv1.ContractPlan) { p.RefUnitsCode = "704" }, quantity: 500, compared: 1200, unit: "796"},
		{name: "the amount, not the price", change: func(p *analyticsv1.ContractPlan) { p.Amount = 750_000 }, quantity: 500, compared: 1500, unit: "796"},
		{name: "two pieces", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "Бланки 2 шт" }, quantity: 2, compared: 300_000, unit: "796"},
		{name: "500000 pieces", change: func(p *analyticsv1.ContractPlan) { p.DescRu, p.Amount = "Бланки 500000 шт", 600_000_000 }, quantity: 500_000, compared: 1200, unit: "796"},

		{name: "one piece", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "Бланки 1 шт" }, compared: 600_000, unit: "796"},
		{name: "500001 pieces", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "Бланки 500001 шт" }, compared: 600_000, unit: "796"},
		{name: "no word for pieces", change: func(p *analyticsv1.ContractPlan) { p.DescRu = "Бланки 500 кг" }, compared: 600_000, unit: "796"},
		{name: "more than one unit bought", change: func(p *analyticsv1.ContractPlan) { p.Count = 2 }, compared: 600_000, unit: "796"},
		{name: "no amount", change: func(p *analyticsv1.ContractPlan) { p.Amount = 0 }, compared: 600_000, unit: "796"},
		{name: "a unit that is not a piece, a set, or a lot", change: func(p *analyticsv1.ContractPlan) { p.RefUnitsCode = "166" }, compared: 600_000, unit: "166"},
	}

	var contracts []*analyticsv1.ContractSnapshot
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		// A group of pieces and a group of kilograms.
		group := items(code, same(1000, 60)...)
		for _, plan := range group[30:] {
			plan.RefUnitsCode = "166"
		}
		contracts = append(contracts, contract(int64(100+i), group...))
		bought := item(1, code, 600_000, func(p *analyticsv1.ContractPlan) { p.DescRu, p.ExtraDescRu = "Бланки 500 шт", "" })
		if c.change != nil {
			c.change(bought)
		}
		contracts = append(contracts, contract(int64(200+i), bought))
	}
	selected := anomalies(t, compute(t, nil, contracts...))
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
				"compared_to": comparedTo, "actual_price": 600_000.0,
				"goszakup_median_price": 1000.0, "goszakup_boundary_price": 1200.0,
			}
			for column, value := range want {
				if got := row[column]; got != value && !near(got, value) {
					t.Errorf("%s = %v, want %v", column, got, value)
				}
			}
		})
	}
}

// The amount is compared with the boundary times the quantity, without
// dividing: 400 for three pieces is 133.333… a piece, which no decimal holds.
func TestPricePerPieceIsComparedExactly(t *testing.T) {
	cases := []struct {
		name   string
		amount float64
		median float64
		want   bool
	}{
		// 360 for three pieces is 120 a piece, 20 percent above 100.
		{"on the boundary", 360, 100, true},
		{"just inside the boundary", 359.99, 100, false},
		// 20 percent above 111.11 is 133.332. The boundary is 133.34, the
		// lowest price in whole tiyn, or 400.02 for three.
		{"on a boundary between two prices", 400.02, 111.11, true},
		{"just inside a boundary between two prices", 400.01, 111.11, false},
	}

	var contracts []*analyticsv1.ContractSnapshot
	for i, c := range cases {
		code := fmt.Sprintf("code-%d", i+1)
		contracts = append(contracts,
			contract(int64(100+i), items(code, same(c.median, 30)...)...),
			contract(int64(200+i), item(1, code, c.amount, func(p *analyticsv1.ContractPlan) {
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
		item(7, "code-1", 110, func(p *analyticsv1.ContractPlan) { p.DescRu, p.ExtraDescRu = " Картон ", "" }),
		item(9, "code-1", 90, func(p *analyticsv1.ContractPlan) { p.DescRu, p.ExtraDescRu = "", "А3" }),
	)
	second.Contract.RegionId = 8
	second.Contract.CustomerBin, second.Contract.SupplierBin = "100000000002", "200000000002"
	second.Customer = &analyticsv1.Company{Pid: 3, Bin: "100000000002", NameRu: "Школа"}
	second.Supplier = &analyticsv1.Company{Pid: 4, Bin: "200000000002", NameRu: "ТОО Лютик"}
	built := compute(t, []*analyticsv1.ReferencePrice{reference("code-1", 95)},
		// The group is fourteen prices of 90, then 100, 110, thirteen of 120,
		// and 500: the median is 105, and 100 and 110 are equally near to it.
		// The quartiles are 90 and 120.
		contract(1, item(8, "code-1", 100, nil), item(5, "code-1", 500, nil)),
		second,
		contract(4, items("code-1", slices.Concat(same(90, 13), same(120, 13))...)...),
		// Another group: its items are not compared with.
		contract(3, items("code-2", same(150, 30)...)...),
	)

	rows := built.Rows(t, anomalousprices.Module.Tables[0])
	if len(rows) != 1 {
		t.Fatalf("got %d anomalies, want 1", len(rows))
	}
	want := map[string]any{
		"contract_id": int64(1), "contract_plan_id": int64(5),
		"ref_enstru_code": "code-1", "ref_enstru_name": "Бумага — А4", "ref_units_code": "796",
		"actual_price": 500.0, "extracted_quantity": int64(0), "compared_price": 500.0,
		"compared_unit_code": "796", "compared_to": "actual price",
		"goszakup_median_price": 105.0, "goszakup_group_size": int64(30),
		// 120 * (120 / 90) ^ 1.5 is 184.7520…
		"goszakup_lower_quartile": 90.0, "goszakup_upper_quartile": 120.0, "goszakup_boundary_price": 184.76,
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
		"goszakup_deviation_pct": 39500.0 / 105, "enstru_deviation_pct": 40500.0 / 95,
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
		contract(1, item(6, "code-1", 100, nil), item(2, "code-1", 500, nil)),
		// Identifiers repeat across contracts: the same item 6 at the same price.
		contract(2, item(6, "code-1", 100, nil), item(3, "code-1", 100, nil)),
		contract(3, items("code-1", slices.Concat(same(90, 14), same(110, 13))...)...),
	)
	rows := built.Rows(t, anomalousprices.Module.Tables[0])
	if len(rows) != 1 {
		t.Fatalf("got %d anomalies, want 1", len(rows))
	}
	if got := fmt.Sprintf("%v/%v", rows[0]["median_contract_id"], rows[0]["median_contract_plan_id"]); got != "2/3" {
		t.Errorf("comparable purchase is %s, want 2/3", got)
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
			contract(1, items("code-1", append(same(100, 29), 120)...)...),
			contract(2, items("code-2", append(same(100, 29), 120)...)...),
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

// After a rollback backend 3.0.7 reads the build of this release until its own
// is published: every column it declared has to be there with its meaning.
func TestABuildKeepsWhatTheReleaseBeforeItReads(t *testing.T) {
	t.Parallel()
	built := compute(t, nil, contract(1, items("10.1", spread(3200)...)...))

	previous := anomalousprices.Module.Tables[0]
	previous.Columns = slices.DeleteFunc(slices.Clone(previous.Columns), func(c module.Column) bool {
		return slices.Contains([]string{
			"goszakup_lower_quartile", "goszakup_upper_quartile", "goszakup_boundary_price",
			"signed_version", "median_signed_version",
		}, c.Name)
	})
	previous.Columns = append(previous.Columns,
		module.Column{Name: "compared_to_source", Kind: module.Text},
		module.Column{Name: "median_price", Kind: module.Number},
		module.Column{Name: "deviation_pct", Kind: module.Number},
		module.Column{Name: "above_median", Kind: module.Flag},
	)
	rows := built.Rows(t, previous)
	if len(rows) != 1 {
		t.Fatalf("got %d anomalies, want 1", len(rows))
	}
	for column, want := range map[string]any{
		"compared_to_source": "goszakup", "median_price": 200.0, "deviation_pct": 1500.0, "above_median": true,
	} {
		if rows[0][column] != want {
			t.Errorf("%s = %v, want %v", column, rows[0][column], want)
		}
	}
}
