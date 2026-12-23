package modules_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/anomalousprices"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/contractfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/directawardconcentration"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/duplicateplancosts"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/minimaldumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/multisupplierfragmentation"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/paymentwithoutact"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/repeatedneed"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/superdumping"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/indicators/unitquantityanomalies"
	"github.com/QaraLabs/adalqarau/src/backend/internal/analytics/modtest"
	analyticsv1 "github.com/QaraLabs/adalqarau/src/backend/internal/pb/analytics/v1"
)

const (
	_directAward = "Из одного источника путем прямого заключения договора"
	_openTender  = "Открытый конкурс"
	_tender      = "Тендер"
	// The status of a contract terminated unilaterally.
	_terminated = 340
	_prices     = "anomalous_prices"
)

// itemSteps are the modules whose evidence is what root contracts were signed
// for, with thresholds that signedContracts meets. Joint bidders read the
// items of a whole market; its own test covers them.
var itemSteps = []modtest.Step{
	{Module: anomalousprices.Module, Params: map[string]float64{
		"min_price": 100_000, "percentage_threshold": 15, "min_group_size": 30, "fence_multiplier": 1.5,
	}},
	{Module: unitquantityanomalies.Module, Params: map[string]float64{"min_group_size": 30, "zscore_threshold": 3}},
	{Module: duplicateplancosts.Module, Params: map[string]float64{"min_duplicate_count": 2}},
	{Module: superdumping.Module, Params: map[string]float64{"sum_threshold": 5_000_000, "percentage_threshold": 20}},
	{Module: minimaldumping.Module, Params: map[string]float64{"sum_threshold": 5_000_000, "percentage_threshold": 5}},
	{Module: contractfragmentation.Module, Params: map[string]float64{"min_sum": 0, "max_sum": 3_000_000, "month_range": 3}},
	{Module: multisupplierfragmentation.Module, Params: map[string]float64{
		"contract_fragmentation_min_sum": 0, "contract_fragmentation_max_sum": 3_000_000,
	}},
	{Module: repeatedneed.Module},
	{Module: directawardconcentration.Module},
	{Module: paymentwithoutact.Module, Params: map[string]float64{
		"min_cell_contracts": 5, "act_coverage_threshold": 0.8, "minimum_contract_sum": 100_000,
		"early_payment_days": 30, "paid_share_threshold": 0.8,
	}},
}

// signedContracts returns contracts that give every module of itemSteps
// something to find.
func signedContracts() []*analyticsv1.ContractSnapshot {
	created := time.Date(2025, 2, 3, 6, 0, 0, 0, time.UTC)
	var all []*analyticsv1.ContractSnapshot
	add := func(id int64, method, customer string, sum float64, items ...*analyticsv1.ContractPlan) *analyticsv1.ContractSnapshot {
		snapshot := &analyticsv1.ContractSnapshot{
			Contract: &analyticsv1.Contract{
				Id: id, RootId: id, FinYear: 2025, RegionId: 1, ContractSum: sum, FaktTradeName: method,
				CustomerBin: customer, SupplierBin: "200000000001", TrdBuyId: 5000 + id,
				RefContractStatusId: 190, RefContractYearTypeId: 1, RefContractTypeId: 1,
				Crdate: timestamppb.New(created.AddDate(0, 0, int(id%10))), LastUpdateDate: timestamppb.New(created),
			},
			Plans: items,
		}
		for i, item := range items {
			item.Id = id*10 + int64(i)
			item.RootrecordId = item.GetId()
			item.IsActive = true
		}
		all = append(all, snapshot)
		return snapshot
	}
	item := func(code string, price float64) *analyticsv1.ContractPlan {
		return &analyticsv1.ContractPlan{
			RefEnstruCode: code, RefUnitsCode: "796", Count: 1, Price: price, Amount: price, DescRu: "Item " + code,
		}
	}

	// Thirty ordinary prices and one far above them.
	for i := range int64(30) {
		add(1+i, _openTender, "100000000001", float64(200_000+i), item("111111.000.000001", float64(200_000+i)))
	}
	add(31, _openTender, "100000000001", 2_000_000, item("111111.000.000001", 2_000_000))
	// A large and a small discount.
	add(40, _openTender, "100000000001", 10_000_000, item("222222.000.000001", 20_000_000))
	add(41, _openTender, "100000000001", 10_000_000, item("222222.000.000002", 10_200_000))
	// The same item twice.
	add(50, _openTender, "100000000001", 600_000, item("333333.000.000001", 300_000), item("333333.000.000001", 300_000))
	// One need bought directly, three times in three days.
	for id := int64(60); id < 63; id++ {
		add(id, _directAward, "100000000002", 2_000_000, item("444444.000.000001", 4_000_000)).
			Payments = []*analyticsv1.Payment{{Id: id, PaySum: 1_000_000, PayDate: timestamppb.New(created.AddDate(0, 0, 14))}}
	}
	// A method in which only one of ten paid contracts has no act.
	for id := int64(70); id < 80; id++ {
		paid := add(id, _tender, "100000000003", 1_000_000, item("555555.000.000001", 1_000_000))
		paid.Payments = []*analyticsv1.Payment{{Id: id, PaySum: 1_000_000, PayDate: timestamppb.New(created.AddDate(0, 0, 14))}}
		if id != 79 {
			paid.Acts = []*analyticsv1.Act{{Id: id}}
		}
	}
	return all
}

// amend registers an amendment of every contract the way the source does: the
// amendment has a copy of each item, and the items of the original are marked
// as deleted.
func amend(contracts []*analyticsv1.ContractSnapshot) []*analyticsv1.ContractSnapshot {
	for _, original := range contracts {
		from := original.GetContract()
		amendment := &analyticsv1.ContractSnapshot{Contract: &analyticsv1.Contract{
			Id: 10_000 + from.GetId(), RootId: from.GetId(), ParentId: from.GetId(),
			FinYear: from.GetFinYear(), RegionId: from.GetRegionId(), ContractSum: from.GetContractSum(),
			FaktTradeName: from.GetFaktTradeName(), CustomerBin: from.GetCustomerBin(), SupplierBin: from.GetSupplierBin(),
			TrdBuyId: from.GetTrdBuyId(), RefContractStatusId: 190, RefContractYearTypeId: 1, RefContractTypeId: 1,
			Crdate: from.GetCrdate(), LastUpdateDate: from.GetLastUpdateDate(),
		}}
		for _, item := range original.GetPlans() {
			amendment.Plans = append(amendment.Plans, &analyticsv1.ContractPlan{
				Id: 1_000_000 + item.GetId(), RootrecordId: item.GetRootrecordId(), IsActive: true,
				RefEnstruCode: item.GetRefEnstruCode(), RefUnitsCode: item.GetRefUnitsCode(), DescRu: item.GetDescRu(),
				Count: item.GetCount(), Price: item.GetPrice(), Amount: item.GetAmount(),
			})
		}
		contracts = append(contracts, amendment)
	}
	return withdraw(contracts, func(c *analyticsv1.Contract) bool { return c.GetId() == c.GetRootId() })
}

func withdraw(contracts []*analyticsv1.ContractSnapshot, of func(*analyticsv1.Contract) bool) []*analyticsv1.ContractSnapshot {
	for _, snapshot := range contracts {
		if !of(snapshot.GetContract()) {
			continue
		}
		for _, item := range snapshot.GetPlans() {
			item.IsActive, item.IsDeleted = false, true
		}
	}
	return contracts
}

// What a contract was signed for does not change when it is amended or
// terminated, although the source then marks its items as deleted: every
// indicator keeps its evidence, and no item counts for both the original and
// the amendment. An item deleted from a contract in force was withdrawn and
// is no evidence.
func TestEvidenceOfAmendedAndTerminatedContracts(t *testing.T) {
	every := func(*analyticsv1.Contract) bool { return true }
	terminated := withdraw(signedContracts(), every)
	for _, snapshot := range terminated {
		snapshot.Contract.RefContractStatusId = _terminated
	}
	tables := func(contracts []*analyticsv1.ContractSnapshot) map[string][]map[string]any {
		built := modtest.Run(t, modtest.Fixtures{Contracts: contracts}, itemSteps...)
		rows := make(map[string][]map[string]any)
		for _, step := range itemSteps {
			for _, table := range step.Module.Tables {
				rows[table.Name] = built.Rows(t, table)
			}
		}
		return rows
	}

	live := tables(signedContracts())
	for name, rows := range live {
		if len(rows) == 0 {
			t.Errorf("%s is empty for contracts in force: the fixtures do not cover it", name)
		}
	}
	if prices := live[_prices]; prices[0]["signed_version"] != false || prices[0]["median_signed_version"] != false {
		t.Errorf("items in force are shown as a former version: %v", prices[0])
	}
	for state, contracts := range map[string][]*analyticsv1.ContractSnapshot{
		"amended": amend(signedContracts()), "terminated": terminated,
	} {
		for name, rows := range tables(contracts) {
			if name == _prices && len(rows) == 1 {
				// The reader is told that these items are no longer in force.
				if rows[0]["signed_version"] != true || rows[0]["median_signed_version"] != true {
					t.Errorf("items of %s contracts are not marked as the signed version: %v", state, rows[0])
				}
				rows[0]["signed_version"], rows[0]["median_signed_version"] = false, false
			}
			if !reflect.DeepEqual(rows, live[name]) {
				t.Errorf("%s of %s contracts differ from those of contracts in force:\n%s\nwant\n%s",
					name, state, brief(rows), brief(live[name]))
			}
		}
	}
	for name, rows := range tables(withdraw(signedContracts(), every)) {
		if name == paymentwithoutact.Module.Tables[0].Name {
			// This indicator needs no item. It only names what was bought.
			if len(rows) != 1 || rows[0]["ref_enstru_code"] != "" {
				t.Errorf("%s names a withdrawn item: %v", name, rows)
			}
			continue
		}
		if len(rows) != 0 {
			t.Errorf("%s counts withdrawn items: %s", name, brief(rows))
		}
	}
}

func brief(rows []map[string]any) string {
	text := fmt.Sprintf("%d rows", len(rows))
	if len(rows) > 0 {
		text += fmt.Sprintf(", the first %v", rows[0])
	}
	return text
}
