package architecture_test

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestIndicatorProtoLayoutMatchesCatalog(t *testing.T) {
	t.Parallel()

	want := []string{
		"accelerated_payments.proto",
		"anomalous_prepayment.proto",
		"anomalous_prices.proto",
		"contract_fragmentation.proto",
		"contract_sum_increase.proto",
		"direct_award_concentration.proto",
		"duplicate_plan_costs.proto",
		"joint_bidders.proto",
		"minimal_dumping.proto",
		"multi_supplier_fragmentation.proto",
		"partnership_intensity.proto",
		"payment_without_act.proto",
		"repeated_need.proto",
		"seasonal_year_end_spike.proto",
		"shared_supplier_contacts.proto",
		"super_dumping.proto",
		"unit_quantity_anomalies.proto",
	}

	entries, err := os.ReadDir(filepath.Join(backendRoot(t), "..", "protobuf", "api", "indicators", "v1"))
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".proto" {
			got = append(got, entry.Name())
		}
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("indicator proto files = %v, want %v", got, want)
	}
}
